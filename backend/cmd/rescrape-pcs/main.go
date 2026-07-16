package main

import (
	"fmt"
	"log"
	"os"

	"tunisianet-scraper/internal/database"
	"tunisianet-scraper/internal/models"
	"tunisianet-scraper/internal/repository"
	"tunisianet-scraper/scraper"
)

// One-shot fixer: rescrape PC categories with the corrected URL/keyword maps.
// Usage: go run ./cmd/rescrape-pcs
func main() {
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://postgres:postgres@localhost:5433/priceradar?sslmode=disable"
	}
	db, err := database.Connect(dbURL)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	repo := repository.NewProductRepository(db)

	save := func(source string, items []models.Product) {
		ok := 0
		for _, p := range items {
			dbp := models.DBProduct{
				Source:       source,
				SourceID:     p.ID,
				Name:         p.Name,
				Slug:         repository.Slugify(p.Name) + "-" + source,
				PriceRaw:     p.Price,
				PriceNumeric: repository.ParsePrice(p.Price),
				ImageURL:     p.Image,
				ProductURL:   p.URL,
				Category:     p.Category,
				InStock:      p.InStock,
			}
			if err := repo.Upsert(dbp); err != nil {
				log.Printf("upsert error: %v", err)
				continue
			}
			ok++
		}
		fmt.Printf("  → %s: saved %d\n", source, ok)
	}

	for _, cat := range []string{"ordinateurs", "informatique"} {
		fmt.Printf("\n=== %s ===\n", cat)

		if items, err := scraper.ScrapeProducts("", cat); err != nil {
			log.Printf("tunisianet: %v", err)
		} else {
			fmt.Printf("[Tunisianet] scraped %d\n", len(items))
			save("tunisianet", items)
		}

		if items, err := scraper.ScrapeMytekProducts("", cat); err != nil {
			log.Printf("mytek: %v", err)
		} else {
			fmt.Printf("[Mytek] scraped %d\n", len(items))
			save("mytek", items)
		}

		if items, err := scraper.ScrapeWikiProducts("", cat); err != nil {
			log.Printf("wiki: %v", err)
		} else {
			fmt.Printf("[Wiki] scraped %d\n", len(items))
			save("wiki", items)
		}

		if items, err := scraper.ScrapeScoopProducts("", cat); err != nil {
			log.Printf("scoop: %v", err)
		} else {
			fmt.Printf("[Scoop] scraped %d\n", len(items))
			save("scoop", items)
		}
	}
	fmt.Println("\nDone.")
}
