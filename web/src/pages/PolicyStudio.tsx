import { useState } from "react";
import { API_BASE } from "../lib/api";

interface Condition {
  attribute: string;
  operator: string;
  value: string;
}

export function PolicyStudio() {
  const [tenant, setTenant] = useState("");
  const [conditions, setConditions] = useState<Condition[]>([{ attribute: "attributes.classification", operator: "eq", value: "internal" }]);
  const [result, setResult] = useState<boolean | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);

  function update(i: number, patch: Partial<Condition>) {
    setConditions((cs) => cs.map((c, idx) => (idx === i ? { ...c, ...patch } : c)));
  }

  async function simulate() {
    setLoading(true);
    setError(null);
    setResult(null);
    try {
      const res = await fetch(`${API_BASE}/policies/simulate`, {
        method: "POST",
        headers: { "Content-Type": "application/json", "X-Tenant-Id": tenant, "X-Profile-Id": "admin" },
        body: JSON.stringify({ conditions, attributes: { attributes: { classification: "internal" } } }),
      });
      if (!res.ok) throw new Error(`request failed (${res.status})`);
      setResult((await res.json()).result);
    } catch (e) {
      setError(e instanceof Error ? e.message : "failed");
    } finally {
      setLoading(false);
    }
  }

  return (
    <section>
      <h2>Policy Studio</h2>
      <label>
        Tenant ID{" "}
        <input value={tenant} onChange={(e) => setTenant(e.target.value)} placeholder="tenant uuid" style={{ padding: "0.4rem", width: 280 }} />
      </label>
      <h3>Conditions</h3>
      {conditions.map((c, i) => (
        <div key={i} style={{ margin: "0.5rem 0", display: "flex", gap: "0.5rem" }}>
          <input value={c.attribute} onChange={(e) => update(i, { attribute: e.target.value })} placeholder="attribute" style={{ padding: "0.4rem" }} />
          <select value={c.operator} onChange={(e) => update(i, { operator: e.target.value })} style={{ padding: "0.4rem" }}>
            <option value="eq">eq</option>
            <option value="neq">neq</option>
            <option value="in">in</option>
            <option value="exists">exists</option>
          </select>
          <input value={c.value} onChange={(e) => update(i, { value: e.target.value })} placeholder="value" style={{ padding: "0.4rem" }} />
        </div>
      ))}
      <button onClick={simulate} disabled={loading || !tenant} style={{ marginTop: "0.5rem" }}>
        {loading ? "Simulating…" : "Simulate"}
      </button>
      {error && <p role="alert" style={{ color: "crimson" }}>{error}</p>}
      {result !== null && (
        <p aria-live="polite" style={{ marginTop: "1rem", fontWeight: "bold", color: result ? "green" : "crimson" }}>
          Result: {result ? "ALLOW" : "DENY"}
        </p>
      )}
    </section>
  );
}