import { useState } from "react";
import { authorize, type AuthorizeInput, type Decision } from "./lib/api";

export default function App() {
  const [decision, setDecision] = useState<Decision | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);

  async function runSample() {
    setLoading(true);
    setError(null);
    const input: AuthorizeInput = {
      tenant_id: "11111111-1111-1111-1111-111111111111",
      subject_id: "user-1",
      action: "document.read",
      resource: "document",
      resource_id: "doc-1",
      relationships: { assigned_user: "user-1" },
      mfa: true,
      step_up_fresh: true,
    };
    try {
      setDecision(await authorize(input));
    } catch (e) {
      setError(e instanceof Error ? e.message : "request failed");
      setDecision(null);
    } finally {
      setLoading(false);
    }
  }

  return (
    <main style={{ fontFamily: "system-ui", maxWidth: 640, margin: "2rem auto" }}>
      <h1>SSO Console</h1>
      <p>Authorization decision explorer.</p>
      <button onClick={runSample} disabled={loading}>
        {loading ? "Evaluating…" : "Run sample decision"}
      </button>
      {error && <p role="alert" style={{ color: "crimson" }}>{error}</p>}
      {decision && (
        <section aria-live="polite" style={{ marginTop: "1rem" }}>
          <h2>
            Effect: <strong>{decision.effect}</strong>
          </h2>
          <p>Policy version: {decision.policy_version}</p>
          <p>Reasons: {decision.reason_codes.join(", ")}</p>
          {decision.obligations.length > 0 && (
            <div>
              <h3>Obligations</h3>
              <ul>
                {decision.obligations.map((o, i) => (
                  <li key={i}>
                    {o.type}
                    {o.fields ? `: ${o.fields.join(", ")}` : ""}
                  </li>
                ))}
              </ul>
            </div>
          )}
        </section>
      )}
    </main>
  );
}