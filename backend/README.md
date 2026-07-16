# PriceRadar TN — Backend (Go / Echo)

Scrapes Wiki.tn, Tunisianet and Mytek on demand, stores everything in
PostgreSQL, and serves it over a small JSON API.

## Setup

1. **Create the database and run the migration:**

   ```bash
   createdb priceradar
   psql "$DATABASE_URL" -f migrations/0001_init.sql
   ```

2. **Configure env vars:**

   ```bash
   cp .env.example .env
   # edit DATABASE_URL if needed
   ```

3. **Install dependencies and run:**

   ```bash
   go mod tidy
   go run ./cmd/api
   ```

   The API listens on `:8080` by default.

## Project layout

```
cmd/api/main.go              entrypoint — wires everything together
internal/config               env var loading
internal/database              postgres connection
internal/models                 Product (scraper DTO), DBProduct, ScrapeRun
internal/repository             SQL: upsert, list/filter, scrape run tracking
internal/services/orchestrator  runs all 3 scrapers, saves results, tracks a run
internal/handlers               Echo HTTP handlers (public + admin)
scraper/                        your 3 original scrapers, adapted (see below)
migrations/0001_init.sql        schema
```

## API

Public:
- `GET /api/products?category=&search=&page=&page_size=` — paginated list
- `GET /api/products/:id` — single product detail
- `GET /api/categories` — distinct categories currently in the DB

Admin (no auth yet, by design — see the earlier discussion about adding it
later if needed):
- `POST /api/admin/scrape` — starts a full scrape in the background, returns `{run_id, status}`
- `GET /api/admin/scrape/status` — `{latest_run, is_running, total_products}`, poll this from the UI
- `GET /api/admin/scrape/history` — last 20 runs

## What changed in the scrapers vs. your originals

- **Wiki.tn** (`scraper/wiki.go`): removed the hardcoded `maxPages = 2` —
  it now paginates until the site returns an empty or partial page (same
  stopping rule your other scrapers already used). Added
  `ScrapeAllWikiCategories()` which loops every category in `wikiCategories`.
- **Tunisianet** (`scraper/tunisianet.go`): pagination logic was already
  correct (loops until no "next" link). Removed the `debug_page.html` file
  write (not appropriate for a server process). Added
  `ScrapeAllTunisianetCategories()` which loops every entry in
  `GetCategories()` — categories without a confirmed direct URL fall back to
  Tunisianet's search using the category name as the query.
- **Mytek** (`scraper/mytek.go`): removed the hardcoded `page <= 3` cap
  (replaced with a generous safety ceiling so a broken response can't loop
  forever). Expanded `mytekCategoryKeywords` to cover all categories, not
  just 4. Added `ScrapeAllMytekCategories()`.

None of the actual scraping selectors/logic were touched — same HTML
selectors, same API endpoint, same HTML fallback.

## A note on testing in this environment

I couldn't fully compile this here: Go's module resolution needs to reach
`golang.org` itself for transitive dependencies (`golang.org/x/net`,
`x/crypto`, etc.), and this sandbox's network policy blocks that domain.
I did verify every file parses correctly and is properly formatted
(`gofmt`). Running `go mod tidy && go run ./cmd/api` on your own machine
(with normal internet access) should resolve dependencies with no changes
needed.
