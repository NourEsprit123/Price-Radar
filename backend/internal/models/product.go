package models

// Product is the plain DTO produced directly by scrapers, before it is
// persisted. Its shape intentionally matches what the original scraper
// files already returned, so the scraper package needs no rewriting.
type Product struct {
	ID       string
	Name     string
	Price    string
	Image    string
	URL      string
	InStock  bool
	Category string
}
