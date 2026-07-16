package scraper

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"tunisianet-scraper/internal/models"

	"github.com/PuerkitoBio/goquery"
)

// mytekCategories maps category names to their direct Mytek category page URLs.
// NOTE: Mytek category pages load products via JavaScript/AJAX, so we cannot
// scrape them with simple HTTP. Instead we use the Magento REST API with keyword
// searches, which is confirmed to work and returns JSON product data directly.
var mytekCategories = map[string]string{
	"smartphones":            "smartphone",
	"informatique":           "Pc Portable",
	"ordinateurs":            "Pc de bureau",
	"composants":             "composant",
	"reseaux":                "routeur",
	"peripheriques":          "clavier",
	"stockage":               "SSD",
	"smartwatch":             "smartwatch",
	"electromenager":         "électroménager",
	"machine a laver":        "machine à laver",
	"lave vaisselle":         "lave vaisselle",
	"fours":                  "four encastrable",
	"aspirateurs":            "aspirateur",
	"telephonie portables":   "téléphone portable",
	"accessoires telephonie": "coque smartphone",
	"telephones fixes":       "téléphone fixe",
	"seche linge":            "sèche linge",
}

// ScrapeMytekProducts walks every page of results for one category using
// the Magento REST API (category pages are JS-rendered so HTML scraping fails).
func ScrapeMytekProducts(query string, category string) ([]models.Product, error) {
	var allProducts []models.Product
	client := &http.Client{Timeout: 15 * time.Second}
	page := 1
	const maxSafetyPages = 100

	// Determine search keyword: explicit query > mapped keyword only (no vague fallback)
	searchQuery := query
	if searchQuery == "" {
		kw, ok := mytekCategories[category]
		if !ok {
			fmt.Printf("⏭️ [Mytek] Catégorie %q ignorée (pas de mot-clé confirmé)\n", category)
			return allProducts, nil
		}
		searchQuery = kw
	}

	for page <= maxSafetyPages {
		fmt.Printf("📥 [Mytek] Page %d — %s (%s)\n", page, category, searchQuery)

		products, err := fetchMytekAPIPage(client, searchQuery, category, page)
		if err != nil {
			fmt.Printf("⚠️ [Mytek API] Erreur page %d: %v\n", page, err)
			break
		}

		if len(products) == 0 {
			fmt.Printf("🏁 [Mytek] Aucun produit trouvé à la page %d. Fin.\n", page)
			break
		}

		for i := range products {
			if products[i].Category == "" {
				products[i].Category = category
			}
		}

		// Drop accessory / irrelevant keyword hits (e.g. "sacoche PC Portable").
		products = filterProducts(products, category)
		if len(products) == 0 {
			// Still advance to next page so we keep scanning the keyword results;
			 // but if we get several empty filtered pages, the API returned only noise.
			page++
			if page > 3 && len(allProducts) == 0 {
				break
			}
			time.Sleep(500 * time.Millisecond)
			continue
		}

		allProducts = append(allProducts, products...)
		page++
		time.Sleep(500 * time.Millisecond)
	}

	return allProducts, nil
}


// ScrapeAllMytekCategories scrapes every known Mytek category end to end.
// This is what the admin "scrape now" action calls for this source.
func ScrapeAllMytekCategories() ([]models.Product, error) {
	var all []models.Product
	for category := range mytekCategories {
		products, err := ScrapeMytekProducts("", category)
		if err != nil {
			fmt.Printf("⚠️ [Mytek] Erreur catégorie %s: %v\n", category, err)
			continue
		}
		all = append(all, products...)
	}
	return all, nil
}

// ScrapeAllMytekWithCallback streams products to onBatch after each category
// finishes, enabling real-time saves to the database.
func ScrapeAllMytekWithCallback(onBatch func([]models.Product)) {
	for category := range mytekCategories {
		products, err := ScrapeMytekProducts("", category)
		if err != nil {
			fmt.Printf("⚠️ [Mytek] Erreur catégorie %s: %v\n", category, err)
			continue
		}
		if len(products) > 0 {
			onBatch(products)
		}
	}
}

func fetchMytekAPIPage(client *http.Client, query string, category string, page int) ([]models.Product, error) {
	var results []models.Product

	apiURL := fmt.Sprintf("https://www.mytek.tn/rest/V1/products?searchCriteria[filter_groups][0][filters][0][field]=name&searchCriteria[filter_groups][0][filters][0][value]=%%25%s%%25&searchCriteria[filter_groups][0][filters][0][condition_type]=like&searchCriteria[pageSize]=24&searchCriteria[currentPage]=%d", url.QueryEscape(query), page)

	req, err := http.NewRequest("GET", apiURL, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/124.0.0.0 Safari/537.36")
	req.Header.Set("Accept", "application/json, text/plain, */*")
	req.Header.Set("X-Requested-With", "XMLHttpRequest")

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("statut HTTP API non-valide: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var data struct {
		Items []struct {
			ID               int     `json:"id"`
			SKU              string  `json:"sku"`
			Name             string  `json:"name"`
			Price            float64 `json:"price"`
			CustomAttributes []struct {
				AttributeCode string      `json:"attribute_code"`
				Value         interface{} `json:"value"`
			} `json:"custom_attributes"`
		} `json:"items"`
	}

	if err := json.Unmarshal(body, &data); err != nil {
		return nil, err
	}

	for _, item := range data.Items {
		p := models.Product{
			ID:       fmt.Sprintf("mytek-%d", item.ID),
			Name:     item.Name,
			Price:    fmt.Sprintf("%.2f TND", item.Price),
			InStock:  true,
			Category: category,
		}

		for _, attr := range item.CustomAttributes {
			if attr.AttributeCode == "image" {
				if valStr, ok := attr.Value.(string); ok {
					p.Image = "https://www.mytek.tn/media/catalog/product" + valStr
				}
			}
			if attr.AttributeCode == "url_key" {
				if valStr, ok := attr.Value.(string); ok {
					p.URL = "https://www.mytek.tn/" + valStr + ".html"
				}
			}
		}

		if p.Name != "" {
			results = append(results, p)
		}
	}

	fmt.Printf("[Mytek API Debug] Extrait avec succès %d produits depuis l'API (Page %d).\n", len(results), page)
	return results, nil
}

// fetchMytekViaStaticParsing scrapes a Mytek page. If pageURL is non-empty it
// is used directly (e.g. a category page). Otherwise it builds a search URL
// from term and page.
func fetchMytekViaStaticParsing(client *http.Client, term string, page int, pageURL string) ([]models.Product, error) {
	var results []models.Product

	if pageURL == "" {
		pageURL = fmt.Sprintf("https://www.mytek.tn/catalogsearch/result/index/?q=%s&p=%d", url.QueryEscape(term), page)
	}

	req, err := http.NewRequest("GET", pageURL, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/124.0.0.0 Safari/537.36")
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,image/webp,*/*;q=0.8")

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("statut HTTP de repli non-valide: %d", resp.StatusCode)
	}

	doc, err := goquery.NewDocumentFromReader(resp.Body)
	if err != nil {
		return nil, err
	}

	doc.Find("li.product-item").Each(func(i int, s *goquery.Selection) {
		nameEl := s.Find(".product-item-link")
		name := strings.TrimSpace(nameEl.Text())

		prodURL, _ := nameEl.Attr("href")

		price := strings.TrimSpace(s.Find("[data-price-type='finalPrice'] .price").Text())
		if price == "" {
			price = strings.TrimSpace(s.Find(".price-box .price").Text())
		}

		imgEl := s.Find(".product-image-photo")
		imgURL, _ := imgEl.Attr("src")
		if imgURL == "" {
			imgURL, _ = imgEl.Attr("data-src")
		}

		id, _ := s.Find(".price-box").Attr("data-product-id")
		if id == "" {
			id = fmt.Sprintf("mytek-html-%d-%d", page, i)
		} else {
			id = "mytek-" + id
		}

		if name != "" {
			results = append(results, models.Product{
				ID:      id,
				Name:    name,
				Price:   price,
				Image:   imgURL,
				URL:     prodURL,
				InStock: true,
			})
		}
	})

	fmt.Printf("[Mytek HTML Debug] Extrait %d produits depuis %s (Page %d).\n", len(results), pageURL, page)
	return results, nil
}
