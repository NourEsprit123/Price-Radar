package repository

import (
	"database/sql"

	"tunisianet-scraper/internal/models"
)

type ScrapeRunRepository struct {
	db *sql.DB
}

func NewScrapeRunRepository(db *sql.DB) *ScrapeRunRepository {
	return &ScrapeRunRepository{db: db}
}

// Create opens a new scrape run row in "running" state and returns its id.
func (r *ScrapeRunRepository) Create() (int, error) {
	var id int
	err := r.db.QueryRow(
		`INSERT INTO scrape_runs (status, started_at) VALUES ('running', now()) RETURNING id`,
	).Scan(&id)
	return id, err
}

func (r *ScrapeRunRepository) Complete(id int, wikiCount, tunisianetCount, mytekCount, scoopCount int) error {
	total := wikiCount + tunisianetCount + mytekCount + scoopCount
	_, err := r.db.Exec(`
		UPDATE scrape_runs
		SET status = 'completed', finished_at = now(),
		    wiki_count = $1, tunisianet_count = $2, mytek_count = $3, scoop_count = $4, total_count = $5
		WHERE id = $6
	`, wikiCount, tunisianetCount, mytekCount, scoopCount, total, id)
	return err
}

func (r *ScrapeRunRepository) UpdateProgress(id int, source string, count int) error {
	var query string
	switch source {
	case "wiki":
		query = `UPDATE scrape_runs SET wiki_count = $1, total_count = wiki_count + tunisianet_count + mytek_count + scoop_count WHERE id = $2`
	case "tunisianet":
		query = `UPDATE scrape_runs SET tunisianet_count = $1, total_count = wiki_count + tunisianet_count + mytek_count + scoop_count WHERE id = $2`
	case "mytek":
		query = `UPDATE scrape_runs SET mytek_count = $1, total_count = wiki_count + tunisianet_count + mytek_count + scoop_count WHERE id = $2`
	case "scoop":
		query = `UPDATE scrape_runs SET scoop_count = $1, total_count = wiki_count + tunisianet_count + mytek_count + scoop_count WHERE id = $2`
	default:
		return nil
	}
	_, err := r.db.Exec(query, count, id)
	return err
}

func (r *ScrapeRunRepository) Fail(id int, errMsg string) error {
	_, err := r.db.Exec(`
		UPDATE scrape_runs
		SET status = 'failed', finished_at = now(), error_message = $1
		WHERE id = $2
	`, errMsg, id)
	return err
}

func (r *ScrapeRunRepository) GetLatest() (*models.ScrapeRun, error) {
	var run models.ScrapeRun
	err := r.db.QueryRow(`
		SELECT id, status, started_at, finished_at, wiki_count, tunisianet_count, mytek_count, scoop_count, total_count, error_message
		FROM scrape_runs ORDER BY id DESC LIMIT 1
	`).Scan(&run.ID, &run.Status, &run.StartedAt, &run.FinishedAt,
		&run.WikiCount, &run.TunisianetCount, &run.MytekCount, &run.ScoopCount, &run.TotalCount, &run.ErrorMessage)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &run, nil
}

func (r *ScrapeRunRepository) List(limit int) ([]models.ScrapeRun, error) {
	rows, err := r.db.Query(`
		SELECT id, status, started_at, finished_at, wiki_count, tunisianet_count, mytek_count, scoop_count, total_count, error_message
		FROM scrape_runs ORDER BY id DESC LIMIT $1
	`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var runs []models.ScrapeRun
	for rows.Next() {
		var run models.ScrapeRun
		if err := rows.Scan(&run.ID, &run.Status, &run.StartedAt, &run.FinishedAt,
			&run.WikiCount, &run.TunisianetCount, &run.MytekCount, &run.ScoopCount, &run.TotalCount, &run.ErrorMessage); err != nil {
			return nil, err
		}
		runs = append(runs, run)
	}
	return runs, nil
}
