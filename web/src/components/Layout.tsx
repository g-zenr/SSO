import type { ReactNode } from "react";

export type Page = "dashboard" | "applications" | "roles" | "audit" | "policy" | "simulator" | "groups" | "grants" | "requests";

const nav: { id: Page; label: string }[] = [
  { id: "dashboard", label: "Dashboard" },
  { id: "applications", label: "Applications" },
  { id: "roles", label: "Roles" },
  { id: "grants", label: "Grants" },
  { id: "groups", label: "Groups" },
  { id: "requests", label: "Access Requests" },
  { id: "audit", label: "Audit Logs" },
  { id: "policy", label: "Policy Studio" },
  { id: "simulator", label: "Simulator" },
];

export function Layout({ page, onNavigate, children }: { page: Page; onNavigate: (p: Page) => void; children: ReactNode }) {
  return (
    <div style={{ display: "flex", minHeight: "100vh", fontFamily: "system-ui" }}>
      <nav aria-label="Primary" style={{ width: 220, background: "#0f172a", color: "#e2e8f0", padding: "1rem" }}>
        <h1 style={{ fontSize: "1.1rem", margin: "0 0 1rem" }}>SSO Console</h1>
        <ul style={{ listStyle: "none", padding: 0, margin: 0 }}>
          {nav.map((n) => (
            <li key={n.id} style={{ margin: "0.25rem 0" }}>
              <button
                onClick={() => onNavigate(n.id)}
                aria-current={page === n.id ? "page" : undefined}
                style={{
                  width: "100%",
                  textAlign: "left",
                  padding: "0.5rem 0.75rem",
                  border: "none",
                  borderRadius: 6,
                  cursor: "pointer",
                  background: page === n.id ? "#1e293b" : "transparent",
                  color: "inherit",
                }}
              >
                {n.label}
              </button>
            </li>
          ))}
        </ul>
      </nav>
      <main style={{ flex: 1, padding: "2rem", background: "#f8fafc" }}>{children}</main>
    </div>
  );
}