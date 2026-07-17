"use client";

import { useRouter, useSearchParams } from "next/navigation";
import { useState, useEffect, useRef } from "react";

export default function SearchBar() {
  const router = useRouter();
  const searchParams = useSearchParams();
  const [query, setQuery] = useState(searchParams.get("search") || "");
  const debounceRef = useRef<ReturnType<typeof setTimeout> | null>(null);

  const MIN_CHARS = 3;

  useEffect(() => {
    if (debounceRef.current) clearTimeout(debounceRef.current);

    debounceRef.current = setTimeout(() => {
      const params = new URLSearchParams(searchParams.toString());
      const trimmed = query.trim();

      if (trimmed.length >= MIN_CHARS) {
        params.set("search", trimmed);
      } else {
        params.delete("search");
      }

      params.set("page", "1"); // Revenir à la page 1 lors d'une nouvelle recherche
      router.push(`/?${params.toString()}`);
    }, 200); // debounce court : affichage quasi instantané dans la grille

    return () => {
      if (debounceRef.current) clearTimeout(debounceRef.current);
    };
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [query]);

  return (
    <div className="hero-search-bar">
      <span className="hero-search-icon">🔍</span>
      <input
        type="text"
        className="hero-search-input"
        placeholder="Rechercher un produit…"
        value={query}
        onChange={(e) => setQuery(e.target.value)}
        autoComplete="off"
      />
    </div>
  );
}
