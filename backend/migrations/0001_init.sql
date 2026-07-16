-- PriceRadar TN — initial schema
-- Run with: psql "$DATABASE_URL" -f migrations/0001_init.sql

CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE IF NOT EXISTS products (
    id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    source         TEXT NOT NULL,               -- 'wiki' | 'tunisianet' | 'mytek'
    source_id      TEXT NOT NULL,                -- raw id from the scraper (e.g. "wiki-123")
    name           TEXT NOT NULL,
    slug           TEXT NOT NULL,
    price_raw      TEXT,                         -- price exactly as scraped, e.g. "1 299,000 DT"
    price_numeric  NUMERIC,                      -- parsed numeric value, for sorting/filtering
    image_url      TEXT,
    product_url    TEXT,
    category       TEXT,
    in_stock       BOOLEAN NOT NULL DEFAULT TRUE,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (source, source_id)
);

CREATE INDEX IF NOT EXISTS idx_products_category ON products (category);
CREATE INDEX IF NOT EXISTS idx_products_source ON products (source);
CREATE INDEX IF NOT EXISTS idx_products_price ON products (price_numeric);

CREATE TABLE IF NOT EXISTS scrape_runs (
    id               SERIAL PRIMARY KEY,
    status           TEXT NOT NULL DEFAULT 'running', -- running | completed | failed
    started_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    finished_at      TIMESTAMPTZ,
    wiki_count       INT NOT NULL DEFAULT 0,
    tunisianet_count INT NOT NULL DEFAULT 0,
    mytek_count      INT NOT NULL DEFAULT 0,
    total_count      INT NOT NULL DEFAULT 0,
    error_message    TEXT
);
