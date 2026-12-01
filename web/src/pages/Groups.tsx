import { useEffect, useState } from "react";
import { API_BASE } from "../lib/api";

export function Groups() {
  const [items, setItems] = useState<any[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [tenant, setTenant] = useState("");
  useEffect(() => {
    if (!tenant) return;
    let c = false;
    setLoading(true); setError(null);
    fetch(`${API_BASE}/groups`, { headers: { "X-Tenant-Id": tenant } })
      .then(async (r) => { if (!r.ok) throw new Error(`(${r.status})`); return r.json(); })
      .then((d) => { if (!c) setItems(d.items ?? []); })
      .catch((e) => { if (!c) setError(e.message); })
      .finally(() => { if (!c) setLoading(false); });
    return () => { c = true; };
  }, [tenant]);
  return (
    <section>
      <h2>Groups</h2>
      <label>Tenant ID <input value={tenant} onChange={(e) => setTenant(e.target.value)} placeholder="uuid" style={{ padding: "0.4rem", width: 300 }} /></label>
      {!tenant && <p style={{ color: "#64748b" }}>Enter a tenant ID.</p>}
      {loading && <p>Loading…</p>}
      {error && <p role="alert" style={{ color: "crimson" }}>{error}</p>}
      {!loading && !error && tenant && items.length === 0 && <p style={{ color: "#64748b" }}>No groups.</p>}
      {items.length > 0 && <ul style={{ background: "white", padding: "1rem 1rem 1rem 2rem", borderRadius: 8 }}>{items.map((g) => <li key={g.id}><strong>{g.name}</strong></li>)}</ul>}
    </section>
  );
}