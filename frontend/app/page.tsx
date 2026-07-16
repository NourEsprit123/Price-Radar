import Link from "next/link";
import { getProducts, getCategories, type CategoryNode } from "@/lib/api";
import ProductCard from "@/components/ProductCard";

export const dynamic = "force-dynamic";

interface SearchParams {
  category?: string;
  search?: string;
  source?: string;
  min_price?: string;
  max_price?: string;
  page?: string;
}

const getCatIcon = (name: string): string => {
  const l = name.toLowerCase();
  if (l.includes("ordinateur") || l.includes("laptop") || l.includes("pc")) return "💻";
  if (l.includes("téléphone") || l.includes("smartphone") || l.includes("mobile") || l.includes("téléphonie")) return "📱";
  if (l.includes("smartwatch") || l.includes("montre")) return "⌚";
  if (l.includes("télévision") || l.includes("tv") || l.includes("écran") || l.includes("monitor")) return "🖥️";
  if (l.includes("clavier") || l.includes("souris") || l.includes("périphérique")) return "⌨️";
  if (l.includes("imprimante") || l.includes("scanner")) return "🖨️";
  if (l.includes("audio") || l.includes("casque") || l.includes("enceinte")) return "🎧";
  if (l.includes("camera") || l.includes("photo")) return "📷";
  if (l.includes("jeux") || l.includes("gaming") || l.includes("console")) return "🎮";
  if (l.includes("réseau") || l.includes("routeur") || l.includes("wifi")) return "📡";
  if (l.includes("stockage") || l.includes("disque") || l.includes("ssd") || l.includes("usb")) return "💾";
  if (l.includes("tablette")) return "📟";
  if (l.includes("processeur") || l.includes("cpu") || l.includes("composant")) return "🔧";
  if (l.includes("informatique")) return "💻";
  if (l.includes("santé") || l.includes("beauté") || l.includes("soins") || l.includes("pharma")) return "💊";
  if (l.includes("bébé") || l.includes("enfant")) return "🍼";
  if (l.includes("aspirateur")) return "🧹";
  if (l.includes("laver") || l.includes("linge") || l.includes("vaisselle")) return "🧺";
  if (l.includes("four")) return "🔥";
  if (l.includes("électroménager") || l.includes("cuisine") || l.includes("maison")) return "🏠";
  return "📦";
};

export default async function HomePage({ searchParams }: { searchParams: SearchParams }) {
  const category = searchParams.category || "";
  const search   = searchParams.search   || "";
  const source   = searchParams.source   || "";
  const minPriceVal = searchParams.min_price ? Number(searchParams.min_price) : undefined;
  const maxPriceVal = searchParams.max_price ? Number(searchParams.max_price) : undefined;
  const page     = Number(searchParams.page) || 1;

 // 1. Appel sécurisé
  const [categories, rawData] = await Promise.all([
    getCategories().catch(() => [] as CategoryNode[]),
    getProducts({ category, search, source, min_price: minPriceVal, max_price: maxPriceVal, page })
      .catch(() => null),
  ]);

  // 2. Création d'une variable de données "sûre" pour éviter le plantage
  const data = rawData || { products: [], total: 0, page: 1, page_size: 24 };

  const totalPages = Math.max(1, Math.ceil(data.total / data.page_size));

  const getFilterUrl = (newParams: Partial<SearchParams>) => {
    const params = new URLSearchParams();
    if (category)                  params.set("category",  category);
    if (search)                    params.set("search",    search);
    if (source)                    params.set("source",    source);
    if (searchParams.min_price)    params.set("min_price", searchParams.min_price);
    if (searchParams.max_price)    params.set("max_price", searchParams.max_price);
    Object.entries(newParams).forEach(([k, v]) => {
      if (v === undefined || v === "") params.delete(k);
      else params.set(k, v);
    });
    return `/?${params.toString()}`;
  };

  const hasFilters = search || source || searchParams.min_price || searchParams.max_price;

  const activeLeafName = (() => {
    for (const group of categories) {
      for (const leaf of group.children || []) {
        if (leaf.slug === category) return leaf.name;
      }
    }
    return category;
  })();

  return (
    <div className="home-container">

      {/* ── HERO ── */}
      <section className="hero-banner">
        <div className="hero-content">
          <span className="hero-pill">🚀 Comparateur de prix tunisien</span>
          <h1>Trouvez le meilleur prix<br />en un instant</h1>
          <p>
            Recherche en temps réel parmi{" "}
            <strong>{data.total.toLocaleString("fr-TN")}</strong>{" "}
            produits chez Wiki.tn, Tunisianet, Mytek et Scoop.tn.
          </p>
        </div>

        {/* Inline search bar inside hero */}
        <form className="hero-search-form" method="get" action="/">
          {category && <input type="hidden" name="category" value={category} />}
          <div className="hero-search-bar">
            <span className="hero-search-icon">🔍</span>
            <input
              type="text"
              name="search"
              id="hero-search"
              className="hero-search-input"
              placeholder="Rechercher un produit…"
              defaultValue={search}
              autoComplete="off"
            />
            <button type="submit" className="hero-search-btn">Rechercher</button>
          </div>
        </form>
      </section>

      {/* ── CATALOG LAYOUT ── */}
      <div className="catalog-layout">

        {/* ══ SIDEBAR — categories only ══ */}
        <aside className="catalog-sidebar">
          <div className="sidebar-header">
            <span className="sidebar-header-icon">🗂️</span>
            <span>Catalogues</span>
          </div>

          <nav>
            <ul className="cat-list">
              <li>
                <Link
                  href={getFilterUrl({ category: "", page: "1" })}
                  className={`cat-link${!category ? " cat-link--active" : ""}`}
                >
                  <span className="cat-link-icon">⚡</span>
                  <span className="cat-link-label">Tous les produits</span>
                  {!category && <span className="cat-link-dot" />}
                </Link>
              </li>

              {categories.map((group) => (
                <li key={group.slug} className="cat-group">
                  <div className="cat-group-header" aria-hidden="true">
                    <span className="cat-group-label">{group.name}</span>
                  </div>
                  <ul className="cat-group-list">
                    {(group.children || []).map((leaf) => {
                      const active = category === leaf.slug;
                      const empty = leaf.count === 0;
                      return (
                        <li key={leaf.slug}>
                          <Link
                            href={getFilterUrl({ category: leaf.slug, page: "1" })}
                            className={`cat-link cat-link--child${active ? " cat-link--active" : ""}${empty ? " cat-link--empty" : ""}`}
                            title={empty ? "Aucun produit scrapé pour cette catégorie" : undefined}
                          >
                            <span className="cat-link-icon">{getCatIcon(leaf.name)}</span>
                            <span className="cat-link-label">{leaf.name}</span>
                            <span className="cat-link-count">{leaf.count}</span>
                            {active && <span className="cat-link-dot" />}
                          </Link>
                        </li>
                      );
                    })}
                  </ul>
                </li>
              ))}
            </ul>
          </nav>
        </aside>

        {/* ══ MAIN ══ */}
        <main className="catalog-main">

          {/* TOP FILTER BAR */}
          <form className="filter-bar" method="get" action="/">
            {category && <input type="hidden" name="category" value={category} />}

            {/* Store select */}
            <div className="filter-bar-group">
              <label className="filter-bar-label" htmlFor="store-select">Boutique</label>
              <div className="filter-bar-select-wrap">
                <select id="store-select" name="source" defaultValue={source} className="filter-bar-select">
                  <option value="">Toutes</option>
                  <option value="wiki">Wiki.tn</option>
                  <option value="tunisianet">Tunisianet</option>
                  <option value="mytek">Mytek</option>
                  <option value="scoop">Scoop.tn</option>
                </select>
              </div>
            </div>

            {/* Price range */}
            <div className="filter-bar-group">
              <label className="filter-bar-label">Prix (DT)</label>
              <div className="filter-bar-price">
                <input
                  type="number"
                  name="min_price"
                  placeholder="Min"
                  defaultValue={searchParams.min_price || ""}
                  className="filter-bar-price-input"
                  min="0"
                />
                <span className="filter-bar-price-sep">–</span>
                <input
                  type="number"
                  name="max_price"
                  placeholder="Max"
                  defaultValue={searchParams.max_price || ""}
                  className="filter-bar-price-input"
                  min="0"
                />
              </div>
            </div>

            <div className="filter-bar-actions">
              <button type="submit" className="filter-bar-btn-apply">Appliquer</button>
              {hasFilters && (
                <Link
                  href={category ? `/?category=${encodeURIComponent(category)}` : "/"}
                  className="filter-bar-btn-reset"
                >
                  ✕ Effacer
                </Link>
              )}
            </div>

            {/* Active filter chips */}
            {hasFilters && (
              <div className="active-chips">
                {search   && <span className="chip">🔍 {search}</span>}
                {source   && <span className="chip chip--store">🏪 {source}</span>}
                {searchParams.min_price && <span className="chip">Min {searchParams.min_price} DT</span>}
                {searchParams.max_price && <span className="chip">Max {searchParams.max_price} DT</span>}
              </div>
            )}
          </form>

          {/* Results info */}
          <div className="results-header">
            <h2 className="results-title">{activeLeafName || "Tous les produits"}</h2>
            <span className="results-count">{data.total.toLocaleString("fr-TN")} résultats</span>
          </div>

         {/* Grid */}
          {(!data.products || data.products.length === 0) ? (
            <div className="empty-state">
              <div className="empty-icon">⏳</div>
              <h3>Aucun produit disponible</h3>
              <p>La base de données est vide ou aucun produit ne correspond à vos critères.</p>
              <Link href="/" className="btn-primary">Tout réinitialiser</Link>
            </div>
          ) : (
            <>
              <div className="product-grid">
                {data.products.map((p) => <ProductCard key={p.id} product={p} />)}
              </div>

              {totalPages > 1 && (
                <div className="pagination">
                  {page > 1
                    ? <Link href={getFilterUrl({ page: String(page - 1) })} className="page-btn">← Précédent</Link>
                    : <span className="page-btn page-btn--disabled">← Précédent</span>}

                  <span className="page-info">
                    <strong>{page}</strong> / <strong>{totalPages}</strong>
                  </span>

                  {page < totalPages
                    ? <Link href={getFilterUrl({ page: String(page + 1) })} className="page-btn">Suivant →</Link>
                    : <span className="page-btn page-btn--disabled">Suivant →</span>}
                </div>
              )}
            </>
          )}
        </main>
      </div>
    </div>
  );
}
