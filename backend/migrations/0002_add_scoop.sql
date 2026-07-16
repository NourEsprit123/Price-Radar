-- Migration: add scoop_count column to scrape_runs
-- Run with: psql "$DATABASE_URL" -f migrations/0002_add_scoop.sql

ALTER TABLE scrape_runs ADD COLUMN IF NOT EXISTS scoop_count INT NOT NULL DEFAULT 0;

-- Allow the source column comment to reflect the new source.
COMMENT ON COLUMN products.source IS 'wiki | tunisianet | mytek | scoop';
