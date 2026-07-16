# PriceRadar TN — Frontend (Next.js)

Public catalog + admin backoffice UI, talking to the Go/Echo API.

## Setup

```bash
cp .env.local.example .env.local
# edit .env.local if your API isn't on localhost:8080

npm install
npm run dev
```

Visit http://localhost:3000 for the catalog, http://localhost:3000/admin for the backoffice.

## Pages

- `app/page.tsx` — homepage: search box, category filter, paginated product grid.
  Reads `GET /api/products` and `GET /api/categories`.
- `app/products/[id]/page.tsx` — product detail page (image, price, stock, link
  back to the original site). Reads `GET /api/products/:id`.
- `app/admin/page.tsx` — backoffice: a single "Lancer le scraping" button,
  live stats, and a history table of past runs. Polls
  `GET /api/admin/scrape/status` every 3s and calls
  `POST /api/admin/scrape` to start a run.

## Notes

- `lib/api.ts` is the only place that talks to the backend — change
  `NEXT_PUBLIC_API_URL` there (via env) if you deploy the API elsewhere.
- No admin authentication is implemented (matches what we agreed on earlier —
  add it later if `/admin` needs to be restricted).
