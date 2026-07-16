# PriceRadar TN

A price-comparison catalog for Tunisian tech/appliance products, scraped
from Wiki.tn, Tunisianet and Mytek.

- `backend/` — Go + Echo API, PostgreSQL storage, admin-triggered scraper
- `frontend/` — Next.js catalog + product detail pages + admin backoffice

See `backend/README.md` and `frontend/README.md` for setup. Quick start:

```bash
# 1. Database
createdb priceradar
psql "$DATABASE_URL" -f backend/migrations/0001_init.sql

# 2. Backend
cd backend
cp .env.example .env
go mod tidy
go run ./cmd/api        # listens on :8080

# 3. Frontend (separate terminal)
cd frontend
cp .env.local.example .env.local
npm install
npm run dev             # http://localhost:3000
```

Then open **http://localhost:3000/admin** and click **"Lancer le
scraping"**. It runs once, scrapes every category and every page across all
three sites, and saves everything to Postgres. Once it finishes, the
products show up on the homepage.
