package scraper

import (
	"fmt"

	"tunisianet-scraper/internal/models"
)

// filterProducts keeps only products whose name matches the target category.
func filterProducts(products []models.Product, category string) []models.Product {
	if category == "" || len(products) == 0 {
		return products
	}
	kept := products[:0:0]
	dropped := 0
	for _, p := range products {
		if ProductMatchesCategory(p.Name, category) {
			kept = append(kept, p)
		} else {
			dropped++
		}
	}
	if dropped > 0 {
		fmt.Printf("🧹 Filtré %d hors-sujet pour %s\n", dropped, category)
	}
	return kept
}
