package models

import "time"

// ScrapeRun records the outcome of one full "run once" scraping pass.
type ScrapeRun struct {
	ID              int        `json:"id" db:"id"`
	Status          string     `json:"status" db:"status"` // running | completed | failed
	StartedAt       time.Time  `json:"started_at" db:"started_at"`
	FinishedAt      *time.Time `json:"finished_at" db:"finished_at"`
	WikiCount       int        `json:"wiki_count" db:"wiki_count"`
	TunisianetCount int        `json:"tunisianet_count" db:"tunisianet_count"`
	MytekCount      int        `json:"mytek_count" db:"mytek_count"`
	ScoopCount      int        `json:"scoop_count" db:"scoop_count"`
	TotalCount      int        `json:"total_count" db:"total_count"`
	ErrorMessage    *string    `json:"error_message" db:"error_message"`
}
