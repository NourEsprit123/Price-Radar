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

// IMPORTANT : ces URLs doivent être vérifiées une par une en naviguant sur
// https://www.tunisianet.com.tn (menu "Toutes nos catégories"), puis en copiant
// l'URL exacte affichée dans la barre d'adresse pour chaque catégorie.
// Categories NOT listed here are skipped entirely (no search fallback) so we
// never pollute the catalog with random keyword-search junk.
var categories = map[string]string{
	// Informatique
	"informatique":  "https://www.tunisianet.com.tn/301-pc-portable-tunisie",
	"ordinateurs":   "https://www.tunisianet.com.tn/701-ordinateur-de-bureau",
	"composants":    "https://www.tunisianet.com.tn/406-composant-informatique",
	"reseaux":       "https://www.tunisianet.com.tn/438-reseau",
	"peripheriques": "https://www.tunisianet.com.tn/700-accessoires-et-peripheriques",
	"stockage":      "https://www.tunisianet.com.tn/669-disques-internes",

	// Téléphonie
	"smartphones":            "https://www.tunisianet.com.tn/596-smartphone-tunisie",
	"telephonie portables":   "https://www.tunisianet.com.tn/377-telephone-portable-tunisie",
	"accessoires telephonie": "https://www.tunisianet.com.tn/378-accessoire-telephonie-mobile-tunisie",
	"telephones fixes":       "https://www.tunisianet.com.tn/462-telephone-fixe",
	"smartwatch":             "https://www.tunisianet.com.tn/650-smartwatch",

	// Électroménager
	"electromenager":  "https://www.tunisianet.com.tn/521-electromenager-tunisie",
	"aspirateurs":     "https://www.tunisianet.com.tn/558-aspirateur-tunisie-vapeur",
	"machine a laver": "https://www.tunisianet.com.tn/528-machine-a-laver",
	"seche linge":     "https://www.tunisianet.com.tn/741-seche-linge",
	"lave vaisselle":  "https://www.tunisianet.com.tn/541-lave-vaisselle-tunisie",
	"fours":           "https://www.tunisianet.com.tn/737-four-encastrable",

	// Santé & Beauté (best available matching pages)
	"sante beaute":     "https://www.tunisianet.com.tn/524-entretien-soin",
	"soins personnels": "https://www.tunisianet.com.tn/560-beaute-masculine",
	"moniteurs sante":  "https://www.tunisianet.com.tn/562-sante-connectee-bien-etre-massage",
}

func getHTTPClient() *http.Client {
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

// ScrapeProducts récupère TOUTES les pages de résultats disponibles de manière dynamique
// pour une seule catégorie (ou recherche).
func ScrapeProducts(query string, category string) ([]models.Product, error) {
	var allProducts []models.Product
	baseURL := buildURL(query, category)
	if baseURL == "" {
		fmt.Printf("⏭️ [Tunisianet] Catégorie %q ignorée (pas d'URL confirmée)\n", category)
		return allProducts, nil
	}
	client := getHTTPClient()
	seenIDs := map[string]bool{}

	page := 1
	const maxPages = 500
	for page <= maxPages {
		pageURL := addPageParam(baseURL, page)
		fmt.Printf("📥 [Tunisianet] Scraping Page %d: %s\n", page, pageURL)

		products, _, err := scrapePageWithDoc(client, pageURL, category)
		if err != nil {
			fmt.Printf("⚠️ [Tunisianet] Arrêt ou erreur à la page %d: %v\n", page, err)
			return allProducts, nil
		}

		if len(products) == 0 {
			fmt.Printf("🏁 [Tunisianet] Plus de produits trouvés. Fin à la page %d.\n", page)
			break
		}

		// Detect infinite loop: if all products on this page were already seen, stop.
		newCount := 0
		for _, p := range products {
			if !seenIDs[p.ID] {
				seenIDs[p.ID] = true
				newCount++
			}
		}
		if newCount == 0 {
			fmt.Printf("🏁 [Tunisianet] Boucle détectée (page %d répète les mêmes produits). Fin.\n", page)
			break
		}

		kept := products[:0]
		for _, p := range products {
			if productMatchesCategory(p.Name, category) {
				kept = append(kept, p)
			}
		}
		allProducts = append(allProducts, kept...)
		page++
		time.Sleep(300 * time.Millisecond)
	}

	return allProducts, nil
}

// ScrapeAllTunisianetCategories loops through every category with a confirmed
// Tunisianet URL and scrapes every page of each.
func ScrapeAllTunisianetCategories() ([]models.Product, error) {
	var all []models.Product
	for _, category := range GetTunisianetCategories() {
		products, err := ScrapeProducts("", category)
		if err != nil {
			fmt.Printf("⚠️ [Tunisianet] Erreur catégorie %s: %v\n", category, err)
			continue
		}
		all = append(all, products...)
	}
	return all, nil
}

// ScrapeAllTunisianetWithCallback streams products to onBatch after every page,
// enabling real-time saves to the database.
func ScrapeAllTunisianetWithCallback(onBatch func([]models.Product)) {
	for _, category := range GetTunisianetCategories() {
		ScrapeProductsWithCallback("", category, onBatch)
	}
}

// ScrapeProductsWithCallback is like ScrapeProducts but calls onBatch after
// each page so products can be persisted immediately rather than all at once.
func ScrapeProductsWithCallback(query string, category string, onBatch func([]models.Product)) {
	baseURL := buildURL(query, category)
	if baseURL == "" {
		fmt.Printf("⏭️ [Tunisianet] Catégorie %q ignorée (pas d'URL confirmée)\n", category)
		return
	}
	client := getHTTPClient()
	seenIDs := map[string]bool{}

	page := 1
	const maxPages = 500
	for page <= maxPages {
		pageURL := addPageParam(baseURL, page)
		fmt.Printf("📥 [Tunisianet] Scraping Page %d: %s\n", page, pageURL)

		products, _, err := scrapePageWithDoc(client, pageURL, category)
		if err != nil {
			fmt.Printf("⚠️ [Tunisianet] Arrêt ou erreur à la page %d: %v\n", page, err)
			return
		}

		if len(products) == 0 {
			fmt.Printf("🏁 [Tunisianet] Plus de produits trouvés. Fin à la page %d.\n", page)
			break
		}

		// Detect infinite loop: if all products on this page were already seen, stop.
		var newProducts []models.Product
		for _, p := range products {
			if !seenIDs[p.ID] {
				seenIDs[p.ID] = true
				newProducts = append(newProducts, p)
			}
		}
		if len(newProducts) == 0 {
			fmt.Printf("🏁 [Tunisianet] Boucle détectée (page %d répète les mêmes produits). Fin.\n", page)
			break
		}

		kept := newProducts[:0]
		for _, p := range newProducts {
			if productMatchesCategory(p.Name, category) {
				kept = append(kept, p)
			}
		}
		if len(kept) > 0 {
			onBatch(kept)
		}
		page++
		time.Sleep(300 * time.Millisecond)
	}
}

func scrapePageWithDoc(client *http.Client, pageURL string, category string) ([]models.Product, *goquery.Document, error) {
	var products []models.Product

	req, err := http.NewRequest("GET", pageURL, nil)
	if err != nil {
		return nil, nil, err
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
		return nil, nil, err
	}
	defer resp.Body.Close()

	var reader io.Reader
	if resp.Header.Get("Content-Encoding") == "gzip" {
		gzReader, err := gzip.NewReader(resp.Body)
		if err != nil {
			return nil, nil, err
		}
		defer gzReader.Close()
		reader = gzReader
	} else {
		reader = resp.Body
	}

	doc, err := goquery.NewDocumentFromReader(reader)
	if err != nil {
		return nil, nil, err
	}

	doc.Find("article.product-miniature").Each(func(i int, s *goquery.Selection) {
		product := models.Product{}

		// Retrieve product URL first
		product.URL, _ = s.Find("h2.product-title a").Attr("href")
		// Use the data-id-product attribute if present; otherwise fall back to URL; otherwise deterministic fallback.
		pid := s.AttrOr("data-id-product", "")
		if pid != "" {
			product.ID = pid
		} else if product.URL != "" {
			product.ID = product.URL
		} else {
			product.ID = fmt.Sprintf("%s-%d", category, i+1)
		}
		product.Name = strings.TrimSpace(s.Find("h2.product-title a").Text())

		product.Image, _ = s.Find(".wb-image-block img").Attr("src")
		if product.Image == "" {
			product.Image, _ = s.Find(".wb-image-block img").Attr("data-src")
		}

		product.Price = strings.TrimSpace(s.Find(".price").First().Text())
		product.Category = category

		product.InStock = !strings.Contains(strings.ToLower(s.Text()), "hors stock")

		if product.Name != "" {
			products = append(products, product)
		}
	})

	return products, doc, nil
}

func addPageParam(baseURL string, page int) string {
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

func buildURL(query string, category string) string {
	if query != "" {
		return fmt.Sprintf("https://www.tunisianet.com.tn/recherche?controller=search&s=%s", url.QueryEscape(query))
	}

	if category != "" {
		if catURL, ok := categories[category]; ok {
			return catURL
		}
		// No search fallback — unknown categories must be added to `categories`
		// with a verified URL, otherwise we pollute the DB with junk results.
		return ""
	}

	return "https://www.tunisianet.com.tn/301-pc-portable-tunisie"
}

// GetTunisianetCategories returns only categories that have a confirmed
// Tunisianet URL (no keyword-search guesses).
func GetTunisianetCategories() []string {
	cats := make([]string, 0, len(categories))
	for c := range categories {
		cats = append(cats, c)
	}
	return cats
}

// GetCategories lists every leaf category in our taxonomy. Prefer
 // GetTunisianetCategories / per-source maps when scraping a specific site.
func GetCategories() []string {
	return []string{
		"informatique",
		"composants",
		"ordinateurs",
		"reseaux",
		"peripheriques",
		"stockage",
		"telephonie portables",
		"smartphones",
		"accessoires telephonie",
		"telephones fixes",
		"smartwatch",
		"sante beaute",
		"toiletries",
		"moniteurs sante",
		"bebe enfants",
		"pharmaceutiques",
		"soins personnels",
		"electromenager",
		"aspirateurs",
		"machine a laver",
		"seche linge",
		"lave vaisselle",
		"fours",
	}
}
