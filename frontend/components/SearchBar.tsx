"use client";

import { useRouter, useSearchParams } from "next/navigation";
import { useState, useEffect, useRef } from "react";
import Link from "next/link";
import { getProducts, type Product } from "@/lib/api";

export default function SearchBar() {
  const router = useRouter();
  const searchParams = useSearchParams();
  const [query, setQuery] = useState(searchParams.get("search") || "");

  // 👇 Résultats affichés en direct sous la barre (issus d'Elasticsearch)
  const [liveResults, setLiveResults] = useState<Product[]>([]);
  const [showDropdown, setShowDropdown] = useState(false);
  const [searching, setSearching] = useState(false);
  const containerRef = useRef<HTMLDivElement>(null);
  const debounceRef = useRef<ReturnType<typeof setTimeout> | null>(null);

  const MIN_CHARS = 2;

  // Ferme le dropdown si on clique en dehors
  useEffect(() => {
    function handleClickOutside(event: MouseEvent) {
      if (containerRef.current && !containerRef.current.contains(event.target as Node)) {
        setShowDropdown(false);
      }
    }
    document.addEventListener("mousedown", handleClickOutside);
    return () => document.removeEventListener("mousedown", handleClickOutside);
  }, []);

  // 👇 Recherche live directement depuis Elasticsearch, dès quelques lettres tapées
  useEffect(() => {
    if (debounceRef.current) clearTimeout(debounceRef.current);

    const trimmed = query.trim();

    if (trimmed.length < MIN_CHARS) {
      setLiveResults([]);
      setShowDropdown(false);
      return;
    }

    debounceRef.current = setTimeout(async () => {
      setSearching(true);
      try {
        // Appel direct au backend -> ProductHandler.List -> repository.SearchProducts (Elasticsearch)
        const data = await getProducts({ search: trimmed, page: 1 });
        setLiveResults(data.products.slice(0, 8)); // top 8 suggestions
        setShowDropdown(true);
      } catch (err) {
        console.error("Erreur recherche live:", err);
      } finally {
        setSearching(false);
      }
    }, 200); // debounce court : quasi instantané

    return () => {
      if (debounceRef.current) clearTimeout(debounceRef.current);
    };
  }, [query]);

  // Recherche complète (page de résultats) quand on valide avec Entrée
  const goToFullResults = () => {
    setShowDropdown(false);
    const params = new URLSearchParams(searchParams.toString());
    if (query.trim()) params.set("search", query.trim());
    else params.delete("search");
    params.set("page", "1");
    router.push(`/?${params.toString()}`);
  };

  return (
    <div ref={containerRef} className="hero-search-bar-wrapper" style={{ position: "relative" }}>
      <div className="hero-search-bar">
        <span className="hero-search-icon">🔍</span>
        <input
          type="text"
          className="hero-search-input"
          placeholder="Rechercher un produit…"
          value={query}
          onChange={(e) => setQuery(e.target.value)}
          onFocus={() => {
            if (liveResults.length > 0) setShowDropdown(true);
          }}
          onKeyDown={(e) => {
            if (e.key === "Enter") goToFullResults();
          }}
          autoComplete="off"
        />
      </div>

      {/* 👇 Dropdown de résultats en direct (Elasticsearch) */}
      {showDropdown && (
        <div
          style={{
            position: "absolute",
            top: "100%",
            left: 0,
            right: 0,
            marginTop: "6px",
            background: "white",
            border: "1px solid #e5e7eb",
            borderRadius: "12px",
            boxShadow: "0 10px 30px rgba(0,0,0,0.12)",
            maxHeight: "420px",
            overflowY: "auto",
            zIndex: 50,
          }}
        >
          {searching && (
            <div style={{ padding: "14px 16px", fontSize: "14px", color: "#9ca3af" }}>
              Recherche en cours...
            </div>
          )}

          {!searching && liveResults.length === 0 && (
            <div style={{ padding: "14px 16px", fontSize: "14px", color: "#9ca3af" }}>
              Aucun résultat pour "{query}"
            </div>
          )}

          {!searching &&
            liveResults.map((product) => (
              <Link
                key={product.id}
                href={`/products/${product.id}`}
                onClick={() => setShowDropdown(false)}
                style={{
                  display: "flex",
                  alignItems: "center",
                  gap: "12px",
                  padding: "10px 16px",
                  borderBottom: "1px solid #f3f4f6",
                  textDecoration: "none",
                  color: "inherit",
                }}
              >
                {product.image_url ? (
                  <img
                    src={product.image_url}
                    alt={product.name}
                    style={{ width: "40px", height: "40px", objectFit: "contain", flexShrink: 0 }}
                  />
                ) : (
                  <div
                    style={{
                      width: "40px",
                      height: "40px",
                      background: "#f3f4f6",
                      borderRadius: "6px",
                      flexShrink: 0,
                    }}
                  />
                )}
                <div style={{ minWidth: 0, flex: 1 }}>
                  <div
                    style={{
                      fontSize: "14px",
                      fontWeight: 600,
                      whiteSpace: "nowrap",
                      overflow: "hidden",
                      textOverflow: "ellipsis",
                    }}
                  >
                    {product.name}
                  </div>
                  <div style={{ fontSize: "13px", color: "#4f46e5", fontWeight: 700 }}>
                    {product.price_raw || "Prix N/A"}
                  </div>
                </div>
                {product.source && (
                  <span
                    style={{
                      fontSize: "10px",
                      background: "#f3f4f6",
                      color: "#6b7280",
                      padding: "3px 8px",
                      borderRadius: "999px",
                      flexShrink: 0,
                    }}
                  >
                    {product.source}
                  </span>
                )}
              </Link>
            ))}

          {!searching && liveResults.length > 0 && (
            <button
              onClick={goToFullResults}
              style={{
                width: "100%",
                textAlign: "center",
                padding: "10px 16px",
                fontSize: "13px",
                fontWeight: 600,
                color: "#4f46e5",
                background: "#f9fafb",
                border: "none",
                cursor: "pointer",
              }}
            >
              Voir tous les résultats →
            </button>
          )}
        </div>
      )}
    </div>
  );
}
