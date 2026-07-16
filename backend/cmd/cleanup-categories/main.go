package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	_ "github.com/lib/pq"
	"tunisianet-scraper/scraper"
)

// Cleans existing products that no longer match their category rules, and
 // moves phone accessories mis-tagged as smartphones into accessoires telephonie.
func main() {
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://postgres:postgres@localhost:5433/priceradar?sslmode=disable"
	}
	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	rows, err := db.Query(`SELECT id, name, category FROM products`)
	if err != nil {
		log.Fatal(err)
	}
	defer rows.Close()

	type row struct {
		id, name, category string
	}
	var all []row
	for rows.Next() {
		var r row
		if err := rows.Scan(&r.id, &r.name, &r.category); err != nil {
			log.Fatal(err)
		}
		all = append(all, r)
	}

	moved, deleted, kept := 0, 0, 0
	for _, r := range all {
		// Rehome accessories stuck in smartphones.
		if r.category == "smartphones" && scraper.ProductMatchesCategory(r.name, "accessoires telephonie") &&
			!scraper.ProductMatchesCategory(r.name, "smartphones") {
			if _, err := db.Exec(`UPDATE products SET category = 'accessoires telephonie', updated_at = now() WHERE id = $1`, r.id); err != nil {
				log.Printf("move error: %v", err)
				continue
			}
			moved++
			continue
		}

		if scraper.ProductMatchesCategory(r.name, r.category) {
			kept++
			continue
		}
		if _, err := db.Exec(`DELETE FROM products WHERE id = $1`, r.id); err != nil {
			log.Printf("delete error: %v", err)
			continue
		}
		deleted++
	}

	fmt.Printf("Kept %d | Moved accessories→accessoires telephonie %d | Deleted junk %d\n", kept, moved, deleted)

	fmt.Println("\nCounts after cleanup:")
	crows, err := db.Query(`SELECT category, COUNT(*) FROM products GROUP BY 1 ORDER BY 1`)
	if err != nil {
		log.Fatal(err)
	}
	defer crows.Close()
	for crows.Next() {
		var cat string
		var n int
		_ = crows.Scan(&cat, &n)
		fmt.Printf("  %-25s %d\n", cat, n)
	}
}
