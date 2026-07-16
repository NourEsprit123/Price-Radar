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
		n := 0
		for _, p := range items {
			dbp := models.DBProduct{
				Source: source, SourceID: p.ID, Name: p.Name,
				Slug: repository.Slugify(p.Name) + "-" + source,
				PriceRaw: p.Price, PriceNumeric: repository.ParsePrice(p.Price),
				ImageURL: p.Image, ProductURL: p.URL, Category: p.Category, InStock: p.InStock,
			}
			if err := repo.Upsert(dbp); err != nil {
				continue
			}
			n++
		}
		fmt.Printf("  → %s saved %d\n", source, n)
	}

	cats := []string{"accessoires telephonie", "fours", "smartphones", "composants", "stockage", "peripheriques"}
	for _, cat := range cats {
		fmt.Printf("\n=== %s ===\n", cat)
		if items, err := scraper.ScrapeProducts("", cat); err == nil {
			fmt.Printf("[TN] %d raw-filtered\n", len(items))
			save("tunisianet", items)
		}
		if items, err := scraper.ScrapeMytekProducts("", cat); err == nil {
			fmt.Printf("[Mytek] %d\n", len(items))
			save("mytek", items)
		}
		if items, err := scraper.ScrapeWikiProducts("", cat); err == nil {
			fmt.Printf("[Wiki] %d\n", len(items))
			save("wiki", items)
		}
	}
	fmt.Println("\nDone.")
}
