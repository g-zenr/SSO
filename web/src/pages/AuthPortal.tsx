import { useState } from "react";
import { supabase } from "../lib/supabase";

type Mode = "login" | "register" | "recovery";

export function AuthPortal({ onLoggedIn }: { onLoggedIn: (email: string) => void }) {
  const [mode, setMode] = useState<Mode>("login");
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [info, setInfo] = useState<string | null>(null);

  async function submit(e: React.FormEvent) {
    e.preventDefault();
    setLoading(true);
    setError(null);
    setInfo(null);
    try {
      if (mode === "login") {
        const { data, error } = await supabase.auth.signInWithPassword({ email, password });
        if (error) throw error;
        onLoggedIn(data.user?.email ?? email);
      } else if (mode === "register") {
        const { error } = await supabase.auth.signUp({ email, password });
        if (error) throw error;
        setInfo("Registration successful. Check your email to verify (Mailpit locally).");
      } else {
        const { error } = await supabase.auth.resetPasswordForEmail(email);
        if (error) throw error;
        setInfo("Password recovery email sent (check Mailpit locally).");
      }
    } catch (e) {
      setError(e instanceof Error ? e.message : "authentication failed");
    } finally {
      setLoading(false);
    }
  }

  return (
    <main style={{ fontFamily: "system-ui", maxWidth: 420, margin: "4rem auto" }}>
      <h1>SSO Identity</h1>
      <div role="tablist" style={{ display: "flex", gap: "0.5rem", marginBottom: "1rem" }}>
        {(["login", "register", "recovery"] as Mode[]).map((m) => (
          <button key={m} role="tab" aria-selected={mode === m} onClick={() => setMode(m)} style={{ padding: "0.4rem 0.8rem" }}>
            {m}
          </button>
        ))}
      </div>
      <form onSubmit={submit} style={{ display: "grid", gap: "0.75rem" }}>
        <label>
          Email
          <input type="email" required value={email} onChange={(e) => setEmail(e.target.value)} style={{ display: "block", width: "100%", padding: "0.5rem" }} />
        </label>
        {mode !== "recovery" && (
          <label>
            Password
            <input type="password" required minLength={8} value={password} onChange={(e) => setPassword(e.target.value)} style={{ display: "block", width: "100%", padding: "0.5rem" }} />
          </label>
        )}
        <button type="submit" disabled={loading}>{loading ? "Please wait…" : mode === "login" ? "Sign in" : mode === "register" ? "Register" : "Send recovery email"}</button>
      </form>
      {error && <p role="alert" style={{ color: "crimson" }}>{error}</p>}
      {info && <p role="status" style={{ color: "green" }}>{info}</p>}
    </main>
  );
}