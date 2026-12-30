import "./globals.css";

export const metadata = {
  title: "DisiScanner Vuln Lab",
  description: "Intentionally vulnerable app for learning and for testing DisiScanner. Localhost only.",
};

export default function RootLayout({ children }) {
  return (
    <html lang="en">
      <body>
        <div className="warn">
          ⚠ INTENTIONALLY VULNERABLE — for learning and for testing the DisiScanner scanner. Run on localhost only. Never deploy.
        </div>
        <nav className="nav">
          <a href="/" className="brand">
            DISISCANNER <span className="accent">&lt;vuln-lab&gt;</span>
          </a>
          <div className="links">
            <a href="/">Labs</a>
            <a href="/admin">Admin</a>
            <a href="/search?q=hello">Search</a>
          </div>
        </nav>
        {children}
      </body>
    </html>
  );
}
