"use client";
import { useRouter, useSearchParams } from "next/navigation";
import { useState, useEffect } from "react";

export default function SearchBar() {
  const router = useRouter();
  const searchParams = useSearchParams();
  const [query, setQuery] = useState(searchParams.get("search") || "");

  // Effet pour mettre à jour l'URL dynamiquement
  useEffect(() => {
    const delayDebounceFn = setTimeout(() => {
      const params = new URLSearchParams(searchParams.toString());
      if (query) params.set("search", query);
      else params.delete("search");
      
      params.set("page", "1"); // Revenir à la page 1 lors d'une nouvelle recherche
      router.push(`/?${params.toString()}`);
    }, 300); // Délai de 300ms pour ne pas spammer le serveur

    return () => clearTimeout(delayDebounceFn);
  }, [query, router, searchParams]);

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