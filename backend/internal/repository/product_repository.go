package repository

import (
	"database/sql"
	"fmt"
	"strconv"
	"strings"

	"tunisianet-scraper/internal/models"

	"github.com/google/uuid"
)

type ProductRepository struct {
	db *sql.DB
}

func NewProductRepository(db *sql.DB) *ProductRepository {
	return &ProductRepository{db: db}
}

// Upsert inserts a new product, or updates it in place if a product with the
// same (source, source_id) already exists. This is what lets the scraper
// re-run safely without creating duplicates every time it runs.
func (r *ProductRepository) Upsert(p models.DBProduct) error {
	if p.ID == "" {
		p.ID = uuid.NewString()
	}
	const query = `
		INSERT INTO products
			(id, source, source_id, name, slug, price_raw, price_numeric, image_url, product_url, category, in_stock, created_at, updated_at)
		VALUES
			($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, now(), now())
		ON CONFLICT (source, source_id) DO UPDATE SET
			name          = EXCLUDED.name,
			slug          = EXCLUDED.slug,
			price_raw     = EXCLUDED.price_raw,
			price_numeric = EXCLUDED.price_numeric,
			image_url     = EXCLUDED.image_url,
			product_url   = EXCLUDED.product_url,
			category      = EXCLUDED.category,
			in_stock      = EXCLUDED.in_stock,
			updated_at    = now()
	`
	_, err := r.db.Exec(query,
		p.ID, p.Source, p.SourceID, p.Name, p.Slug,
		p.PriceRaw, p.PriceNumeric, p.ImageURL, p.ProductURL,
		p.Category, p.InStock,
	)
	return err
}

// List returns a paginated, optionally filtered set of products.
func (r *ProductRepository) List(category, search, source string, minPrice, maxPrice float64, page, pageSize int) ([]models.DBProduct, int, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 24
	}
	offset := (page - 1) * pageSize

	where := []string{"1=1"}
	args := []interface{}{}
	argIdx := 1

	if category != "" {
		where = append(where, fmt.Sprintf("category = $%d", argIdx))
		args = append(args, category)
		argIdx++
	}
	if search != "" {
		where = append(where, fmt.Sprintf("name ILIKE $%d", argIdx))
		args = append(args, "%"+search+"%")
		argIdx++
	}
	if source != "" {
		where = append(where, fmt.Sprintf("source = $%d", argIdx))
		args = append(args, source)
		argIdx++
	}
	if minPrice > 0 {
		where = append(where, fmt.Sprintf("price_numeric >= $%d", argIdx))
		args = append(args, minPrice)
		argIdx++
	}
	if maxPrice > 0 {
		where = append(where, fmt.Sprintf("price_numeric <= $%d", argIdx))
		args = append(args, maxPrice)
		argIdx++
	}
	whereClause := strings.Join(where, " AND ")

	var total int
	countQuery := "SELECT COUNT(*) FROM products WHERE " + whereClause
	if err := r.db.QueryRow(countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	query := fmt.Sprintf(`
		SELECT id, source, source_id, name, slug, price_raw, price_numeric,
		       image_url, product_url, category, in_stock, created_at, updated_at
		FROM products
		WHERE %s
		ORDER BY price_numeric ASC NULLS LAST, created_at DESC
		LIMIT $%d OFFSET $%d
	`, whereClause, argIdx, argIdx+1)
	args = append(args, pageSize, offset)

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var products []models.DBProduct
	for rows.Next() {
		var p models.DBProduct
		if err := rows.Scan(&p.ID, &p.Source, &p.SourceID, &p.Name, &p.Slug,
			&p.PriceRaw, &p.PriceNumeric, &p.ImageURL, &p.ProductURL,
			&p.Category, &p.InStock, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, 0, err
		}
		products = append(products, p)
	}
	return products, total, nil
}

func (r *ProductRepository) GetByID(id string) (*models.DBProduct, error) {
	const query = `
		SELECT id, source, source_id, name, slug, price_raw, price_numeric,
		       image_url, product_url, category, in_stock, created_at, updated_at
		FROM products WHERE id = $1
	`
	var p models.DBProduct
	err := r.db.QueryRow(query, id).Scan(&p.ID, &p.Source, &p.SourceID, &p.Name, &p.Slug,
		&p.PriceRaw, &p.PriceNumeric, &p.ImageURL, &p.ProductURL,
		&p.Category, &p.InStock, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *ProductRepository) DistinctCategories() ([]string, error) {
	rows, err := r.db.Query(`
		SELECT DISTINCT category FROM products
		WHERE category IS NOT NULL AND category != ''
		ORDER BY category
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var cats []string
	for rows.Next() {
		var c string
		if err := rows.Scan(&c); err != nil {
			return nil, err
		}
		cats = append(cats, c)
	}
	return cats, nil
}

func (r *ProductRepository) Count() (int, error) {
	var count int
	err := r.db.QueryRow("SELECT COUNT(*) FROM products").Scan(&count)
	return count, err
}

// Slugify turns a product name into a URL-friendly slug.
func Slugify(name string) string {
	s := strings.ToLower(strings.TrimSpace(name))
	replacer := strings.NewReplacer(
		" ", "-", "/", "-", "'", "", "\"", "", ",", "", ".", "",
		"(", "", ")", "", "&", "et",
	)
	s = replacer.Replace(s)
	for strings.Contains(s, "--") {
		s = strings.ReplaceAll(s, "--", "-")
	}
	return strings.Trim(s, "-")
}

// ParsePrice extracts a numeric value from a raw scraped price string like
// "1 299,000 DT" or "120.50 TND", returning nil if nothing usable is found.
func ParsePrice(raw string) *float64 {
	if raw == "" {
		return nil
	}
	var b strings.Builder
	for _, r := range raw {
		switch {
		case r >= '0' && r <= '9':
			b.WriteRune(r)
		case r == '.' || r == ',':
			b.WriteRune('.')
		}
	}
	cleaned := b.String()
	if cleaned == "" {
		return nil
	}
	// Collapse multiple separators (thousands + decimal) into a single
	// decimal point at the last occurrence, e.g. "1.299.000" -> "1299.000".
	if strings.Count(cleaned, ".") > 1 {
		parts := strings.Split(cleaned, ".")
		last := parts[len(parts)-1]
		cleaned = strings.Join(parts[:len(parts)-1], "") + "." + last
	}
	val, err := strconv.ParseFloat(cleaned, 64)
	if err != nil {
		return nil
	}
	return &val
}
