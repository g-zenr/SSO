import { useEffect, useState } from "react";
import { API_BASE } from "../lib/api";

export function AccessRequests() {
  const [items, setItems] = useState<any[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [tenant, setTenant] = useState("");
  useEffect(() => {
    if (!tenant) return;
    let c = false;
    setLoading(true); setError(null);
    fetch(`${API_BASE}/access-requests`, { headers: { "X-Tenant-Id": tenant } })
      .then(async (r) => { if (!r.ok) throw new Error(`(${r.status})`); return r.json(); })
      .then((d) => { if (!c) setItems(d.items ?? []); })
      .catch((e) => { if (!c) setError(e.message); })
      .finally(() => { if (!c) setLoading(false); });
    return () => { c = true; };
  }, [tenant]);
  return (
    <section>
      <h2>Access Requests</h2>
      <label>Tenant ID <input value={tenant} onChange={(e) => setTenant(e.target.value)} placeholder="uuid" style={{ padding: "0.4rem", width: 300 }} /></label>
      {!tenant && <p style={{ color: "#64748b" }}>Enter a tenant ID.</p>}
      {loading && <p>Loading…</p>}
      {error && <p role="alert" style={{ color: "crimson" }}>{error}</p>}
      {!loading && !error && tenant && items.length === 0 && <p style={{ color: "#64748b" }}>No access requests.</p>}
      {items.length > 0 && (
        <table style={{ marginTop: "1rem", borderCollapse: "collapse", background: "white" }}>
          <thead><tr><th style={{ textAlign: "left", padding: "0.5rem" }}>Requester</th><th style={{ textAlign: "left", padding: "0.5rem" }}>Role</th><th style={{ textAlign: "left", padding: "0.5rem" }}>Status</th></tr></thead>
          <tbody>{items.map((r) => (
            <tr key={r.id} style={{ borderTop: "1px solid #e2e8f0" }}>
              <td style={{ padding: "0.5rem" }}>{r.requester_id}</td>
              <td style={{ padding: "0.5rem" }}>{r.role_id}</td>
              <td style={{ padding: "0.5rem" }}>{r.status}</td>
            </tr>
          ))}</tbody>
        </table>
      )}
    </section>
  );
}