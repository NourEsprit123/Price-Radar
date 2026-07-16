-- Fix display names + sort order for an already-seeded categories table.
-- Leaf slugs stay unchanged (they match products.category).

UPDATE categories SET name = v.name
FROM (VALUES
    ('informatique',           'PC portables'),
    ('ordinateurs',            'PC de bureau'),
    ('sante beaute',           'Général'),
    ('electromenager',         'Général'),
    ('telephonie portables',   'Téléphones portables'),
    ('accessoires telephonie', 'Accessoires')
) AS v(slug, name)
WHERE categories.slug = v.slug;

-- Ensure leaves appear specialized-first, catch-all ("Général") last within each group.
-- We reassign ids via a display-order column if present; otherwise we rely on
-- repository ORDER BY using a fixed slug sort map. See category_repository.go.
