import type { Metadata } from "next";
import "./globals.css";
import Header from "@/components/Header";

export const metadata: Metadata = {
  title: "PriceRadar TN — Comparateur de prix",
  description: "Comparez les prix informatique, téléphonie et électroménager en Tunisie.",
};

export default function RootLayout({ children }: { children: React.ReactNode }) {
  return (
    <html lang="fr">
      <body>
        <Header />
        <main className="container">{children}</main>
      </body>
    </html>
  );
}
