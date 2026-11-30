import { useEffect, useState } from "react";
import { API_BASE } from "../lib/api";

interface AuditEvent {
  id: string;
  action: string;
  decision: string;
  actor_id: string;
  created_at: string;
}

export function Audit() {
  const [items, setItems] = useState<AuditEvent[]>([]);
  const [total, setTotal] = useState(0);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [tenant, setTenant] = useState("");
  const [action, setAction] = useState("");

  useEffect(() => {
    if (!tenant) return;
    let cancelled = false;
    setLoading(true);
    setError(null);
    const q = action ? `?action=${encodeURIComponent(action)}` : "";
    fetch(`${API_BASE}/audit/events${q}`, { headers: { "X-Tenant-Id": tenant } })
      .then(async (r) => {
        if (!r.ok) throw new Error(`request failed (${r.status})`);
        return r.json();
      })
      .then((d) => { if (!cancelled) { setItems(d.items ?? []); setTotal(d.total ?? 0); } })
      .catch((e) => { if (!cancelled) setError(e.message); })
      .finally(() => { if (!cancelled) setLoading(false); });
    return () => { cancelled = true; };
  }, [tenant, action]);

  return (
    <section>
      <h2>Audit Logs</h2>
      <label>
        Tenant ID{" "}
        <input value={tenant} onChange={(e) => setTenant(e.target.value)} placeholder="tenant uuid" style={{ padding: "0.4rem", width: 280 }} />
      </label>
      <label style={{ marginLeft: "1rem" }}>
        Action filter{" "}
        <input value={action} onChange={(e) => setAction(e.target.value)} placeholder="e.g. login" style={{ padding: "0.4rem" }} />
      </label>
      {!tenant && <p style={{ color: "#64748b" }}>Enter a tenant ID to load events.</p>}
      {loading && <p>Loading…</p>}
      {error && <p role="alert" style={{ color: "crimson" }}>{error}</p>}
      {!loading && !error && tenant && items.length === 0 && <p style={{ color: "#64748b" }}>No audit events.</p>}
      {items.length > 0 && (
        <>
          <p>{total} event(s)</p>
          <table style={{ borderCollapse: "collapse", background: "white" }}>
            <thead>
              <tr>
                <th style={{ textAlign: "left", padding: "0.5rem" }}>Time</th>
                <th style={{ textAlign: "left", padding: "0.5rem" }}>Action</th>
                <th style={{ textAlign: "left", padding: "0.5rem" }}>Actor</th>
                <th style={{ textAlign: "left", padding: "0.5rem" }}>Decision</th>
              </tr>
            </thead>
            <tbody>
              {items.map((e) => (
                <tr key={e.id} style={{ borderTop: "1px solid #e2e8f0" }}>
                  <td style={{ padding: "0.5rem" }}>{new Date(e.created_at).toLocaleString()}</td>
                  <td style={{ padding: "0.5rem" }}>{e.action}</td>
                  <td style={{ padding: "0.5rem" }}>{e.actor_id}</td>
                  <td style={{ padding: "0.5rem" }}>{e.decision}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </>
      )}
    </section>
  );
}