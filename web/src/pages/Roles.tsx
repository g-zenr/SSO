import { useEffect, useState } from "react";
import { API_BASE } from "../lib/api";

interface Role {
  id: string;
  key: string;
  name: string;
  is_system: boolean;
}

export function Roles() {
  const [items, setItems] = useState<Role[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [tenant, setTenant] = useState("");

  useEffect(() => {
    if (!tenant) return;
    let cancelled = false;
    setLoading(true);
    setError(null);
    fetch(`${API_BASE}/roles`, { headers: { "X-Tenant-Id": tenant } })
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
      <h2>Roles</h2>
      <label>
        Tenant ID{" "}
        <input value={tenant} onChange={(e) => setTenant(e.target.value)} placeholder="tenant uuid" style={{ padding: "0.4rem", width: 320 }} />
      </label>
      {!tenant && <p style={{ color: "#64748b" }}>Enter a tenant ID to load roles.</p>}
      {loading && <p>Loading…</p>}
      {error && <p role="alert" style={{ color: "crimson" }}>{error}</p>}
      {!loading && !error && tenant && items.length === 0 && <p style={{ color: "#64748b" }}>No roles yet.</p>}
      {items.length > 0 && (
        <ul style={{ background: "white", padding: "1rem 1rem 1rem 2rem", borderRadius: 8 }}>
          {items.map((r) => (
            <li key={r.id} style={{ margin: "0.4rem 0" }}>
              <strong>{r.name}</strong> <code>{r.key}</code> {r.is_system && <em>(system)</em>}
            </li>
          ))}
        </ul>
      )}
    </section>
  );
}