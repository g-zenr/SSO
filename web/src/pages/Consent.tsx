import { useEffect, useState } from "react";
import { supabase } from "../lib/supabase";

// OAuth consent screen: approves or denies via the provider consent endpoint.
export function Consent() {
  const [scopes, setScopes] = useState<string[]>([]);
  const [client, setClient] = useState("");
  const [authorizationId, setAuthorizationId] = useState("");
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [done, setDone] = useState<string | null>(null);

  useEffect(() => {
    const p = new URLSearchParams(window.location.search);
    setClient(p.get("client_id") ?? "");
    setScopes((p.get("scope") ?? "").split(" ").filter(Boolean));
    setAuthorizationId(p.get("authorization_id") ?? "");
  }, []);

  async function decide(approve: boolean) {
    setLoading(true);
    setError(null);
    try {
      const { error } = await supabase.functions.invoke("oauth-consent", {
        body: { authorization_id: authorizationId, approve },
      });
      // Fallback: call the gotrue consent endpoint directly.
      const res = await fetch(`${import.meta.env.VITE_SUPABASE_URL ?? "http://127.0.0.1:54321"}/auth/v1/oauth/consent`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ authorization_id: authorizationId, approve }),
      });
      if (!res.ok && !error) throw new Error(`consent failed (${res.status})`);
      setDone(approve ? "Consent approved. Continuing…" : "Consent denied. No access granted.");
    } catch (e) {
      setError(e instanceof Error ? e.message : "consent failed");
    } finally {
      setLoading(false);
    }
  }

  return (
    <main style={{ fontFamily: "system-ui", maxWidth: 480, margin: "4rem auto" }}>
      <h1>Authorize Application</h1>
      <p><strong>{client}</strong> requests access to:</p>
      <ul>{scopes.map((s) => <li key={s}>{s}</li>)}</ul>
      <div style={{ display: "flex", gap: "0.75rem" }}>
        <button onClick={() => decide(true)} disabled={loading || !authorizationId}>Approve</button>
        <button onClick={() => decide(false)} disabled={loading || !authorizationId}>Deny</button>
      </div>
      {error && <p role="alert" style={{ color: "crimson" }}>{error}</p>}
      {done && <p role="status" style={{ color: "green" }}>{done}</p>}
    </main>
  );
}