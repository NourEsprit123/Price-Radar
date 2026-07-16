import Link from "next/link";

export default function Header() {
  return (
    <header className="site-header">
      <div className="header-inner">
        <Link href="/" className="logo">
          <span className="logo-mark">🚀</span>
          TunisTech Price&nbsp;<span className="logo-sub">TN</span>
        </Link>
        <nav className="nav">
          <Link href="/" className="nav-active">Catalogue</Link>
          <Link href="/admin">Backoffice</Link>
        </nav>
      </div>
    </header>
  );
}
