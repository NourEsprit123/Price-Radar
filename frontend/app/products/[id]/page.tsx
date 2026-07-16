import { notFound } from "next/navigation";
import Link from "next/link";
import { getProduct } from "@/lib/api";

export const dynamic = "force-dynamic";

const sourceLabels: Record<string, string> = {
  wiki: "Wiki.tn",
  tunisianet: "Tunisianet",
  mytek: "Mytek",
};

export default async function ProductPage({ params }: { params: { id: string } }) {
  let product;
  try {
    product = await getProduct(params.id);
  } catch {
    notFound();
  }

  const sourceLabel = sourceLabels[product.source] || product.source;

  return (
    <div className="product-detail">
      <Link href="/" className="back-link">
        ← Retour au catalogue
      </Link>
      <div className="product-detail-grid">
        <div className="product-detail-image">
          {product.image_url ? (
            // eslint-disable-next-line @next/next/no-img-element
            <img src={product.image_url} alt={product.name} />
          ) : (
            <div className="no-image">Pas d&apos;image</div>
          )}
        </div>
        <div className="product-detail-info">
          <span className="eyebrow">
            {sourceLabel} · {product.category || "Non classé"}
          </span>
          <h1>{product.name}</h1>
          <div className="price-tag price-tag-large">
            <span className="price-amount">{product.price_raw || "Prix non disponible"}</span>
          </div>
          <p className={product.in_stock ? "stock-ok" : "stock-out"}>
            {product.in_stock ? "En stock" : "Rupture de stock"}
          </p>
          {product.product_url && (
            <a href={product.product_url} target="_blank" rel="noreferrer" className="btn-primary">
              Voir sur {sourceLabel}
            </a>
          )}
          <dl className="meta-list">
            <dt>Source</dt>
            <dd>{sourceLabel}</dd>
            <dt>Catégorie</dt>
            <dd>{product.category || "—"}</dd>
            <dt>Dernière mise à jour</dt>
            <dd>{new Date(product.updated_at).toLocaleString("fr-FR")}</dd>
          </dl>
        </div>
      </div>
    </div>
  );
}
