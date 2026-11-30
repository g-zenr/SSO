import type { Decision } from "../lib/api";

interface Props {
  onSimulate: () => void;
  decision: Decision | null;
  error: string | null;
  loading: boolean;
}

export function Dashboard({ onSimulate, decision, error, loading }: Props) {
  return (
    <section>
      <h2>Authorization Simulator</h2>
      <p>Evaluate a sample authorization decision against the live API.</p>
      <button onClick={onSimulate} disabled={loading}>
        {loading ? "Evaluating…" : "Run sample decision"}
      </button>
      {error && <p role="alert" style={{ color: "crimson" }}>{error}</p>}
      {decision ? (
        <div aria-live="polite" style={{ marginTop: "1rem", padding: "1rem", background: "white", borderRadius: 8 }}>
          <h3>
            Effect: <strong style={{ color: decision.effect === "allow" ? "green" : "crimson" }}>{decision.effect}</strong>
          </h3>
          <p>Policy version: {decision.policy_version}</p>
          <p>Reasons: {decision.reason_codes.join(", ")}</p>
          {decision.obligations.length > 0 && (
            <div>
              <h4>Obligations</h4>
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
        </div>
      ) : (
        !error && <p style={{ color: "#64748b", marginTop: "1rem" }}>No decision yet. Run the simulator.</p>
      )}
    </section>
  );
}