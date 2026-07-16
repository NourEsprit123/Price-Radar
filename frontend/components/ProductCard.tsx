import Link from "next/link";
import type { Product } from "@/lib/api";

const sourceConfig: Record<string, { label: string; emoji: string; colorClass: string }> = {
  wiki:        { label: "Wiki.tn",      emoji: "🌐", colorClass: "source-wiki" },
  tunisianet:  { label: "Tunisianet",   emoji: "🛒", colorClass: "source-tunisianet" },
  mytek:       { label: "Mytek",        emoji: "⚙️", colorClass: "source-mytek" },
};

export default function ProductCard({ product }: { product: Product }) {
  const src = sourceConfig[product.source] || {
    label: product.source,
    emoji: "🏪",
    colorClass: "source-default",
  };

  return (
    <Link href={`/products/${product.id}`} className="product-card">
      <div className="product-card-image">
        {product.image_url ? (
          // eslint-disable-next-line @next/next/no-img-element
          <img src={product.image_url} alt={product.name} loading="lazy" />
        ) : (
          <div className="no-image">Pas d&apos;image</div>
        )}
        {!product.in_stock && (
          <span className="badge badge-out">Rupture</span>
        )}
      </div>

      <div className="product-card-body">
        <span className={`eyebrow ${src.colorClass}`}>
          {src.emoji}&nbsp;{src.label}
        </span>
        <h3>{product.name}</h3>
        <div className="price-tag">
          <span className="price-amount">{product.price_raw || "Prix N/A"}</span>
          <span className="price-arrow">→</span>
        </div>
      </div>
    </Link>
  );
}
