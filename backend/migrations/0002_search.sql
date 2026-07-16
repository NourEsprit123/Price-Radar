-- PriceRadar TN — search upgrade: full-text search + trigram fallback
-- Run with: psql "$DATABASE_URL" -f migrations/0002_search.sql

CREATE EXTENSION IF NOT EXISTS pg_trgm;

-- 1. A generated column that holds the "smart search" representation of each
--    product: lowercased, stop-words removed, words reduced to their root
--    (stemmed), automatically kept in sync whenever name/category change.
ALTER TABLE products
  ADD COLUMN IF NOT EXISTS search_vector tsvector
  GENERATED ALWAYS AS (
    setweight(to_tsvector('french', coalesce(name, '')), 'A') ||
    setweight(to_tsvector('french', coalesce(category, '')), 'B')
  ) STORED;

-- Index for the smart search (step 1).
CREATE INDEX IF NOT EXISTS idx_products_search_vector
  ON products USING GIN (search_vector);

-- Index for the typo-tolerant fallback (step 2) — trigram similarity on the
-- raw product name.
CREATE INDEX IF NOT EXISTS idx_products_name_trgm
  ON products USING GIN (name gin_trgm_ops);