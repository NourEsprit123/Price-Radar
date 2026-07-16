const isServer = typeof window === "undefined";
const API_URL = isServer
  ? (process.env.INTERNAL_API_URL || "http://backend:8080")
  : (process.env.NEXT_PUBLIC_API_URL || "http://localhost:8888");

export interface Product {
  id: string;
  source: string;
  source_id: string;
  name: string;
  slug: string;
  price_raw: string;
  price_numeric: number | null;
  image_url: string;
  product_url: string;
  category: string;
  in_stock: boolean;
  created_at: string;
  updated_at: string;
}

export interface ProductListResponse {
  products: Product[];
  total: number;
  page: number;
  page_size: number;
}

export async function getProducts(
  params: {
    category?: string;
    search?: string;
    source?: string;
    min_price?: number;
    max_price?: number;
    page?: number;
  } = {}
): Promise<ProductListResponse> {
  const query = new URLSearchParams();
  if (params.category) query.set("category", params.category);
  if (params.search) query.set("search", params.search);
  if (params.source) query.set("source", params.source);
  if (params.min_price !== undefined && params.min_price > 0) query.set("min_price", String(params.min_price));
  if (params.max_price !== undefined && params.max_price > 0) query.set("max_price", String(params.max_price));
  if (params.page) query.set("page", String(params.page));

  const res = await fetch(`${API_URL}/api/products?${query.toString()}`, { cache: "no-store" });
  if (!res.ok) throw new Error("Failed to fetch products");
  return res.json();
}

export async function getProduct(id: string): Promise<Product> {
  const res = await fetch(`${API_URL}/api/products/${id}`, { cache: "no-store" });
  if (!res.ok) throw new Error("Product not found");
  return res.json();
}

export interface CategoryNode {
  id: number;
  name: string;
  slug: string;
  parent_id?: number;
  count: number;
  children?: CategoryNode[];
}

export async function getCategories(): Promise<CategoryNode[]> {
  const res = await fetch(`${API_URL}/api/categories`, { cache: "no-store" });
  if (!res.ok) return [];
  const data = await res.json();
  return data || [];
}

export interface ScrapeRun {
  id: number;
  status: "running" | "completed" | "failed";
  started_at: string;
  finished_at: string | null;
  wiki_count: number;
  tunisianet_count: number;
  mytek_count: number;
  scoop_count: number;
  total_count: number;
  error_message: string | null;
}

export interface ScrapeStatus {
  latest_run: ScrapeRun | null;
  is_running: boolean;
  total_products: number;
}

export async function getScrapeStatus(): Promise<ScrapeStatus> {
  const res = await fetch(`${API_URL}/api/admin/scrape/status`, { cache: "no-store" });
  if (!res.ok) throw new Error("Failed to fetch scrape status");
  return res.json();
}

export async function startScrape(): Promise<{ run_id: number; status: string }> {
  const res = await fetch(`${API_URL}/api/admin/scrape`, { method: "POST" });
  if (!res.ok) {
    const err = await res.json().catch(() => ({ error: "Failed to start scrape" }));
    throw new Error(err.error || "Failed to start scrape");
  }
  return res.json();
}

export async function getScrapeHistory(): Promise<ScrapeRun[]> {
  const res = await fetch(`${API_URL}/api/admin/scrape/history`, { cache: "no-store" });
  if (!res.ok) return [];
  const data = await res.json();
  return data || [];
}
