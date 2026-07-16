"use client";

import { useCallback, useEffect, useState } from "react";
import {
  getScrapeHistory,
  getScrapeStatus,
  startScrape,
  ScrapeRun,
  ScrapeStatus,
} from "@/lib/api";

export default function AdminPage() {
  const [status, setStatus] = useState<ScrapeStatus | null>(null);
  const [history, setHistory] = useState<ScrapeRun[]>([]);
  const [error, setError] = useState<string | null>(null);
  const [starting, setStarting] = useState(false);

  const refresh = useCallback(async () => {
    try {
      const [s, h] = await Promise.all([getScrapeStatus(), getScrapeHistory()]);
      setStatus(s);
      setHistory(h);
    } catch {
      // Backend might not be reachable yet — the next poll will retry.
    }
  }, []);

  useEffect(() => {
    refresh();
    const interval = setInterval(refresh, 3000);
    return () => clearInterval(interval);
  }, [refresh]);

  async function handleStart() {
    setError(null);
    setStarting(true);
    try {
      await startScrape();
      await refresh();
    } catch (e) {
      setError(
        e instanceof Error ? e.message : "Impossible de démarrer le scraping",
      );
    } finally {
      setStarting(false);
    }
  }

  const isRunning = status?.is_running ?? false;

  return (
    <div className="admin">
      <section className="admin-hero">
        <span className="eyebrow">Backoffice</span>
        <h1>Scraping des Sites</h1>
        <p>
          Lance une collecte complète sur Wiki.tn, Tunisianet, Mytek et Scoop.tn
          — toutes les catégories, toutes les pages, en une seule passe.
        </p>
        <button
          className="btn-primary"
          onClick={handleStart}
          disabled={isRunning || starting}
        >
          {isRunning
            ? "Scraping en cours…"
            : starting
              ? "Démarrage…"
              : "Lancer le scraping"}
        </button>
        {error && <p className="stock-out">{error}</p>}
      </section>

      <section className="admin-stats">
        <div className="stat-card">
          <span className="stat-label">Produits en base</span>
          <span className="stat-value">{status?.total_products ?? "—"}</span>
        </div>
        {status?.latest_run && (
          <>
            <div className="stat-card">
              <span className="stat-label">Dernier run</span>
              <span className="stat-value">{status.latest_run.status}</span>
            </div>
            <div className="stat-card">
              <span className="stat-label">Wiki.tn</span>
              <span className="stat-value">{status.latest_run.wiki_count}</span>
            </div>
            <div className="stat-card">
              <span className="stat-label">Tunisianet</span>
              <span className="stat-value">
                {status.latest_run.tunisianet_count}
              </span>
            </div>
            <div className="stat-card">
              <span className="stat-label">Mytek</span>
              <span className="stat-value">
                {status.latest_run.mytek_count}
              </span>
            </div>
            <div className="stat-card">
              <span className="stat-label">Scoop.tn</span>
              <span className="stat-value">
                {status.latest_run.scoop_count}
              </span>
            </div>
          </>
        )}
      </section>

      <section>
        <h2>Historique des runs</h2>
        <table className="history-table">
          <thead>
            <tr>
              <th>#</th>
              <th>Statut</th>
              <th>Démarré</th>
              <th>Terminé</th>
              <th>Total produits</th>
            </tr>
          </thead>
          <tbody>
            {history.length === 0 && (
              <tr>
                <td colSpan={5} style={{ color: "var(--text-dim)" }}>
                  Aucun scraping lancé pour le moment.
                </td>
              </tr>
            )}
            {history.map((run) => (
              <tr key={run.id}>
                <td>{run.id}</td>
                <td>
                  <span className={`status-pill status-${run.status}`}>
                    {run.status}
                  </span>
                </td>
                <td>{new Date(run.started_at).toLocaleString("fr-FR")}</td>
                <td>
                  {run.finished_at
                    ? new Date(run.finished_at).toLocaleString("fr-FR")
                    : "—"}
                </td>
                <td>{run.total_count}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </section>
    </div>
  );
}
