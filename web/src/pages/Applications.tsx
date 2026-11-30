import { useEffect, useState } from "react";
import { API_BASE } from "../lib/api";

interface Application {
  id: string;
  slug: string;
  name: string;
  status: string;
  client_type: string;
}

export function Applications() {
  const [items, setItems] = useState<Application[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [tenant, setTenant] = useState("");

  useEffect(() => {
    if (!tenant) return;
    let cancelled = false;
    setLoading(true);
    setError(null);
    fetch(`${API_BASE}/applications`, { headers: { "X-Tenant-Id": tenant } })
      .then(async (r) => {
        if (!r.ok) throw new Error(`request failed (${r.status})`);
        return r.json();
      })
      .then((d) => { if (!cancelled) setItems(d.items ?? []); })
      .catch((e) => { if (!cancelled) setError(e.message); })
      .finally(() => { if (!cancelled) setLoading(false); });
    return () => { cancelled = true; };
  }, [tenant]);

  return (
    <section>
      <h2>Applications</h2>
      <label>
        Tenant ID{" "}
        <input value={tenant} onChange={(e) => setTenant(e.target.value)} placeholder="tenant uuid" style={{ padding: "0.4rem", width: 320 }} />
      </label>
      {!tenant && <p style={{ color: "#64748b" }}>Enter a tenant ID to load applications.</p>}
      {loading && <p>Loading…</p>}
      {error && <p role="alert" style={{ color: "crimson" }}>{error}</p>}
      {!loading && !error && tenant && items.length === 0 && <p style={{ color: "#64748b" }}>No applications in this tenant.</p>}
      {items.length > 0 && (
        <table style={{ marginTop: "1rem", borderCollapse: "collapse", background: "white" }}>
          <thead>
            <tr>
              <th style={{ textAlign: "left", padding: "0.5rem" }}>Name</th>
              <th style={{ textAlign: "left", padding: "0.5rem" }}>Slug</th>
              <th style={{ textAlign: "left", padding: "0.5rem" }}>Type</th>
              <th style={{ textAlign: "left", padding: "0.5rem" }}>Status</th>
            </tr>
          </thead>
          <tbody>
            {items.map((a) => (
              <tr key={a.id} style={{ borderTop: "1px solid #e2e8f0" }}>
                <td style={{ padding: "0.5rem" }}>{a.name}</td>
                <td style={{ padding: "0.5rem" }}>{a.slug}</td>
                <td style={{ padding: "0.5rem" }}>{a.client_type}</td>
                <td style={{ padding: "0.5rem" }}>{a.status}</td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
    </section>
  );
}