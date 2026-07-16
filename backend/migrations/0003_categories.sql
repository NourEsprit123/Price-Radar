-- Canonical category taxonomy (4 parent groups + leaf slugs matching product.category)
-- Leaf display names are specific so they never repeat the parent group title.

CREATE TABLE IF NOT EXISTS categories (
    id         SERIAL PRIMARY KEY,
    name       TEXT NOT NULL,
    slug       TEXT NOT NULL UNIQUE,
    parent_id  INT REFERENCES categories(id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_categories_parent ON categories (parent_id);

-- Parent groups (slugs prefixed so they never collide with product.category leaf slugs)
INSERT INTO categories (name, slug, parent_id) VALUES
    ('Informatique',   'group-informatique',   NULL),
    ('Téléphonie',     'group-telephonie',     NULL),
    ('Santé & Beauté', 'group-sante-beaute',   NULL),
    ('Électroménager', 'group-electromenager', NULL)
ON CONFLICT (slug) DO NOTHING;

-- Informatique leaves (specialized first; catch-all "Général" last)
INSERT INTO categories (name, slug, parent_id)
SELECT v.name, v.slug, p.id
FROM (VALUES
    (1, 'PC de bureau',  'ordinateurs'),
    (2, 'Composants',    'composants'),
    (3, 'Stockage',      'stockage'),
    (4, 'Réseaux',       'reseaux'),
    (5, 'Périphériques', 'peripheriques'),
    (6, 'PC portables',  'informatique')
) AS v(sort_order, name, slug)
CROSS JOIN categories p
WHERE p.slug = 'group-informatique'
ON CONFLICT (slug) DO NOTHING;

-- Téléphonie leaves
INSERT INTO categories (name, slug, parent_id)
SELECT v.name, v.slug, p.id
FROM (VALUES
    (1, 'Smartphones',         'smartphones'),
    (2, 'Téléphones portables','telephonie portables'),
    (3, 'Smartwatch',          'smartwatch'),
    (4, 'Téléphones fixes',    'telephones fixes'),
    (5, 'Accessoires',         'accessoires telephonie')
) AS v(sort_order, name, slug)
CROSS JOIN categories p
WHERE p.slug = 'group-telephonie'
ON CONFLICT (slug) DO NOTHING;

-- Santé & Beauté leaves
INSERT INTO categories (name, slug, parent_id)
SELECT v.name, v.slug, p.id
FROM (VALUES
    (1, 'Soins personnels', 'soins personnels'),
    (2, 'Moniteurs santé',  'moniteurs sante'),
    (3, 'Toiletries',       'toiletries'),
    (4, 'Bébé & Enfants',   'bebe enfants'),
    (5, 'Pharmaceutiques',  'pharmaceutiques'),
    (6, 'Général',          'sante beaute')
) AS v(sort_order, name, slug)
CROSS JOIN categories p
WHERE p.slug = 'group-sante-beaute'
ON CONFLICT (slug) DO NOTHING;

-- Électroménager leaves
INSERT INTO categories (name, slug, parent_id)
SELECT v.name, v.slug, p.id
FROM (VALUES
    (1, 'Aspirateurs',     'aspirateurs'),
    (2, 'Machine à laver', 'machine a laver'),
    (3, 'Sèche-linge',     'seche linge'),
    (4, 'Lave-vaisselle',  'lave vaisselle'),
    (5, 'Fours',           'fours'),
    (6, 'Général',         'electromenager')
) AS v(sort_order, name, slug)
CROSS JOIN categories p
WHERE p.slug = 'group-electromenager'
ON CONFLICT (slug) DO NOTHING;
