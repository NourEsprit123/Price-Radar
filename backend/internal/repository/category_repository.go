package repository

import (
	"database/sql"

	"tunisianet-scraper/internal/models"
)

type CategoryRepository struct {
	db *sql.DB
}

func NewCategoryRepository(db *sql.DB) *CategoryRepository {
	return &CategoryRepository{db: db}
}

// ListTree returns every parent group with all leaf children, including empty
// categories. Leaf Count is the number of products tagged with that slug;
// parent Count is the sum of its children's counts.
func (r *CategoryRepository) ListTree() ([]models.Category, error) {
	rows, err := r.db.Query(`
		SELECT
			c.id,
			c.name,
			c.slug,
			c.parent_id,
			COALESCE(pc.cnt, 0) AS product_count
		FROM categories c
		LEFT JOIN (
			SELECT category, COUNT(*) AS cnt
			FROM products
			WHERE category IS NOT NULL AND category != ''
			GROUP BY category
		) pc ON pc.category = c.slug
		ORDER BY
			CASE WHEN c.parent_id IS NULL THEN c.id ELSE c.parent_id END,
			c.parent_id NULLS FIRST,
			CASE c.slug
				-- Informatique
				WHEN 'ordinateurs' THEN 1
				WHEN 'composants' THEN 2
				WHEN 'stockage' THEN 3
				WHEN 'reseaux' THEN 4
				WHEN 'peripheriques' THEN 5
				WHEN 'informatique' THEN 6
				-- Téléphonie
				WHEN 'smartphones' THEN 1
				WHEN 'telephonie portables' THEN 2
				WHEN 'smartwatch' THEN 3
				WHEN 'telephones fixes' THEN 4
				WHEN 'accessoires telephonie' THEN 5
				-- Santé & Beauté
				WHEN 'soins personnels' THEN 1
				WHEN 'moniteurs sante' THEN 2
				WHEN 'toiletries' THEN 3
				WHEN 'bebe enfants' THEN 4
				WHEN 'pharmaceutiques' THEN 5
				WHEN 'sante beaute' THEN 99
				-- Électroménager
				WHEN 'aspirateurs' THEN 1
				WHEN 'machine a laver' THEN 2
				WHEN 'seche linge' THEN 3
				WHEN 'lave vaisselle' THEN 4
				WHEN 'fours' THEN 5
				WHEN 'electromenager' THEN 99
				ELSE 50
			END,
			c.id
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	type row struct {
		id       int
		name     string
		slug     string
		parentID sql.NullInt64
		count    int
	}

	var all []row
	for rows.Next() {
		var rrow row
		if err := rows.Scan(&rrow.id, &rrow.name, &rrow.slug, &rrow.parentID, &rrow.count); err != nil {
			return nil, err
		}
		all = append(all, rrow)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	parents := make([]*models.Category, 0)
	byID := make(map[int]*models.Category)

	for _, rrow := range all {
		cat := &models.Category{
			ID:       rrow.id,
			Name:     rrow.name,
			Slug:     rrow.slug,
			Count:    rrow.count,
			Children: []models.Category{},
		}
		if rrow.parentID.Valid {
			pid := int(rrow.parentID.Int64)
			cat.ParentID = &pid
		}
		byID[cat.ID] = cat
	}

	for _, rrow := range all {
		cat := byID[rrow.id]
		if !rrow.parentID.Valid {
			parents = append(parents, cat)
			continue
		}
		parent, ok := byID[int(rrow.parentID.Int64)]
		if !ok {
			continue
		}
		parent.Children = append(parent.Children, *cat)
		parent.Count += cat.Count
	}

	result := make([]models.Category, len(parents))
	for i, p := range parents {
		result[i] = *p
	}
	return result, nil
}
