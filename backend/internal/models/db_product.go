package models

import "time"

// DBProduct is the persisted, API-facing representation of a scraped product.
type DBProduct struct {
	ID           string    `json:"id" db:"id"`
	Source       string    `json:"source" db:"source"`
	SourceID     string    `json:"source_id" db:"source_id"`
	Name         string    `json:"name" db:"name"`
	Slug         string    `json:"slug" db:"slug"`
	PriceRaw     string    `json:"price_raw" db:"price_raw"`
	PriceNumeric *float64  `json:"price_numeric" db:"price_numeric"`
	ImageURL     string    `json:"image_url" db:"image_url"`
	ProductURL   string    `json:"product_url" db:"product_url"`
	Category     string    `json:"category" db:"category"`
	InStock      bool      `json:"in_stock" db:"in_stock"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time `json:"updated_at" db:"updated_at"`
}
