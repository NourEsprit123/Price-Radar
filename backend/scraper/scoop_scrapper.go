package scraper

import (
	"compress/gzip"
	"crypto/tls"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
	"tunisianet-scraper/internal/models"
)

// scoopCategories maps category names to their direct Scoop.tn category page URLs.
// Scoop.tn runs PrestaShop, so category URLs follow the same pattern as Tunisianet.
var scoopCategories = map[string]string{
	"informatique":           "https://www.scoop.tn/fr/cat/2-informatique",
	"smartphones":            "https://www.scoop.tn/fr/cat/93-smartphones",
	"telephonie portables":   "https://www.scoop.tn/fr/cat/13-telephone-portable",
	"composants":             "https://www.scoop.tn/fr/cat/3-composants",
	"ordinateurs":            "https://www.scoop.tn/fr/cat/6-ordinateurs",
	"peripheriques":          "https://www.scoop.tn/fr/cat/5-peripheriques",
	"stockage":               "https://www.scoop.tn/fr/cat/8-stockage",
	"reseaux":                "https://www.scoop.tn/fr/cat/4-reseaux",
	"electromenager":         "https://www.scoop.tn/fr/cat/16-electromenager",
	"smartwatch":             "https://www.scoop.tn/fr/cat/94-smartwatch",
	"accessoires telephonie": "https://www.scoop.tn/fr/cat/14-accessoires-telephonie",
}

func getScoopHTTPClient() *http.Client {
	transport := &http.Transport{
		TLSClientConfig: &tls.Config{
			InsecureSkipVerify: true,
		},
		DialContext: (&net.Dialer{
			Timeout:   30 * time.Second,
			KeepAlive: 30 * time.Second,
		}).DialContext,
		TLSHandshakeTimeout:   30 * time.Second,
		ResponseHeaderTimeout: 30 * time.Second,
	}
	return &http.Client{
		Timeout:   60 * time.Second,
		Transport: transport,
	}
}

// ScrapeScoopProducts fetches ALL result pages for a single Scoop.tn category
// (or search query). It is safe against infinite loops via a seen-ID map.
func ScrapeScoopProducts(query string, category string) ([]models.Product, error) {
	var allProducts []models.Product
	baseURL := buildScoopURL(query, category)
	if baseURL == "" {
		fmt.Printf("⏭️ [Scoop.tn] Catégorie %q ignorée (pas d'URL confirmée)\n", category)
		return allProducts, nil
	}
	client := getScoopHTTPClient()
	seenIDs := map[string]bool{}

	page := 1
	const maxPages = 500
	for page <= maxPages {
		pageURL := addScoopPageParam(baseURL, page)
		fmt.Printf("📥 [Scoop.tn] Scraping Page %d: %s\n", page, pageURL)

		products, err := scrapeScoopPage(client, pageURL, category)
		if err != nil {
			fmt.Printf("⚠️ [Scoop.tn] Arrêt ou erreur à la page %d: %v\n", page, err)
			return allProducts, nil
		}

		if len(products) == 0 {
			fmt.Printf("🏁 [Scoop.tn] Plus de produits trouvés. Fin à la page %d.\n", page)
			break
		}

		// Detect infinite loop: stop if every product on this page was already seen.
		newCount := 0
		for _, p := range products {
			if !seenIDs[p.ID] {
				seenIDs[p.ID] = true
				newCount++
			}
		}
		if newCount == 0 {
			fmt.Printf("🏁 [Scoop.tn] Boucle détectée (page %d répète les mêmes produits). Fin.\n", page)
			break
		}

		allProducts = append(allProducts, filterProducts(products, category)...)
		page++
		time.Sleep(300 * time.Millisecond)
	}

	return allProducts, nil
}

// ScrapeAllScoopCategories loops through every known Scoop.tn category and
 // scrapes every page. This is what the admin "scrape now" action calls.
func ScrapeAllScoopCategories() ([]models.Product, error) {
	var all []models.Product
	for category := range scoopCategories {
		products, err := ScrapeScoopProducts("", category)
		if err != nil {
			fmt.Printf("⚠️ [Scoop.tn] Erreur catégorie %s: %v\n", category, err)
			continue
		}
		all = append(all, products...)
	}
	return all, nil
}

// ScrapeAllScoopWithCallback streams products to onBatch after every page,
// enabling real-time saves to the database.
func ScrapeAllScoopWithCallback(onBatch func([]models.Product)) {
	for category := range scoopCategories {
		ScrapeScoopProductsWithCallback("", category, onBatch)
	}
}

// ScrapeScoopProductsWithCallback is like ScrapeScoopProducts but calls onBatch
// after each page so products can be persisted immediately.
func ScrapeScoopProductsWithCallback(query string, category string, onBatch func([]models.Product)) {
	baseURL := buildScoopURL(query, category)
	if baseURL == "" {
		fmt.Printf("⏭️ [Scoop.tn] Catégorie %q ignorée (pas d'URL confirmée)\n", category)
		return
	}
	client := getScoopHTTPClient()
	seenIDs := map[string]bool{}

	page := 1
	const maxPages = 500
	for page <= maxPages {
		pageURL := addScoopPageParam(baseURL, page)
		fmt.Printf("📥 [Scoop.tn] Scraping Page %d: %s\n", page, pageURL)

		products, err := scrapeScoopPage(client, pageURL, category)
		if err != nil {
			fmt.Printf("⚠️ [Scoop.tn] Arrêt ou erreur à la page %d: %v\n", page, err)
			return
		}

		if len(products) == 0 {
			fmt.Printf("🏁 [Scoop.tn] Plus de produits trouvés. Fin à la page %d.\n", page)
			break
		}

		var newProducts []models.Product
		for _, p := range products {
			if !seenIDs[p.ID] {
				seenIDs[p.ID] = true
				newProducts = append(newProducts, p)
			}
		}
		if len(newProducts) == 0 {
			fmt.Printf("🏁 [Scoop.tn] Boucle détectée (page %d répète les mêmes produits). Fin.\n", page)
			break
		}

		kept := filterProducts(newProducts, category)
		if len(kept) > 0 {
			onBatch(kept)
		}
		page++
		time.Sleep(300 * time.Millisecond)
	}
}

// scrapeScoopPage fetches and parses one listing page from Scoop.tn.
// Scoop.tn uses PrestaShop 1.7, so the HTML structure mirrors Tunisianet:
//   - product container : article.product-miniature
//   - title link        : h2.product-title a  (or .product-title a)
//   - price             : .price  (first match to avoid crossed-out old price)
//   - image             : .product-thumbnail img  or  .wb-image-block img
//   - data-id-product   : on the <article> element
func scrapeScoopPage(client *http.Client, pageURL string, category string) ([]models.Product, error) {
	var products []models.Product

	req, err := http.NewRequest("GET", pageURL, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36")
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,image/webp,*/*;q=0.8")
	req.Header.Set("Accept-Language", "fr-FR,fr;q=0.9")
	req.Header.Set("Accept-Encoding", "gzip, deflate")
	req.Header.Set("Connection", "keep-alive")
	req.Header.Set("Upgrade-Insecure-Requests", "1")
	req.Header.Set("Cache-Control", "max-age=0")

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	// Scoop.tn sometimes returns 404 on out-of-range pages — treat as "no more pages".
	if resp.StatusCode == http.StatusNotFound {
		return nil, nil
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("statut HTTP inattendu: %d", resp.StatusCode)
	}

	var reader io.Reader
	if resp.Header.Get("Content-Encoding") == "gzip" {
		gzReader, err := gzip.NewReader(resp.Body)
		if err != nil {
			return nil, err
		}
		defer gzReader.Close()
		reader = gzReader
	} else {
		reader = resp.Body
	}

	doc, err := goquery.NewDocumentFromReader(reader)
	if err != nil {
		return nil, err
	}

	// Cloudflare / bot-protection check.
	pageTitle := strings.TrimSpace(doc.Find("title").Text())
	if strings.Contains(pageTitle, "Just a moment") || strings.Contains(pageTitle, "Attention Required") {
		fmt.Printf("🚫 [Scoop.tn] Protection bot détectée sur %s — page ignorée\n", pageURL)
		return nil, fmt.Errorf("bot protection")
	}

	doc.Find("article.product-miniature").Each(func(i int, s *goquery.Selection) {
		product := models.Product{}

		// Product URL (also used as a fallback ID).
		product.URL, _ = s.Find(".product-title a, h2.product-title a, h3.product-title a").Attr("href")

		// Prefer the data-id-product attribute; fall back to URL or positional key.
		pid := s.AttrOr("data-id-product", "")
		if pid != "" {
			product.ID = "scoop-" + pid
		} else if product.URL != "" {
			product.ID = "scoop-" + product.URL
		} else {
			product.ID = fmt.Sprintf("scoop-%s-%d", category, i+1)
		}

		product.Name = strings.TrimSpace(s.Find(".product-title a, h2.product-title a, h3.product-title a").Text())

		// Image — try several common PrestaShop slots.
		product.Image, _ = s.Find(".product-thumbnail img, .wb-image-block img, img.replace-2x").Attr("src")
		if product.Image == "" {
			product.Image, _ = s.Find(".product-thumbnail img, .wb-image-block img, img.replace-2x").Attr("data-src")
		}

		// Price — take the first .price element to avoid the crossed-out old price.
		product.Price = strings.TrimSpace(s.Find(".price").First().Text())

		product.Category = category

		// Stock: Scoop.tn adds a "hors stock" label when out of stock.
		product.InStock = !strings.Contains(strings.ToLower(s.Text()), "hors stock")

		if product.Name != "" {
			products = append(products, product)
		}
	})

	fmt.Printf("✅ [Scoop.tn] %d produits extraits depuis %s\n", len(products), pageURL)
	return products, nil
}

// buildScoopURL constructs the base URL for a Scoop.tn search or category page.
func buildScoopURL(query string, category string) string {
	if query != "" {
		return fmt.Sprintf("https://www.scoop.tn/fr/recherche?controller=search&s=%s", url.QueryEscape(query))
	}
	if category != "" {
		if catURL, ok := scoopCategories[category]; ok {
			return catURL
		}
		return ""
	}
	return "https://www.scoop.tn/fr/cat/2-informatique"
}

// addScoopPageParam appends a ?page=N query parameter to a Scoop.tn URL.
// Page 1 is returned as-is (no parameter needed).
func addScoopPageParam(baseURL string, page int) string {
	if page <= 1 {
		return baseURL
	}
	parsed, err := url.Parse(baseURL)
	if err != nil {
		return baseURL
	}
	q := parsed.Query()
	q.Set("page", fmt.Sprintf("%d", page))
	parsed.RawQuery = q.Encode()
	return parsed.String()
}
