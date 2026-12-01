import { useState } from "react";
import { authorize, type AuthorizeInput, type Decision } from "./lib/api";
import { Layout } from "./components/Layout";
import { Dashboard } from "./pages/Dashboard";
import { Applications } from "./pages/Applications";
import { Roles } from "./pages/Roles";
import { Audit } from "./pages/Audit";
import { PolicyStudio } from "./pages/PolicyStudio";
import { Groups } from "./pages/Groups";
import { Grants } from "./pages/Grants";
import { AccessRequests } from "./pages/AccessRequests";
import { AuthPortal } from "./pages/AuthPortal";

type Page = "dashboard" | "applications" | "roles" | "audit" | "policy" | "simulator" | "groups" | "grants" | "requests";

export default function App() {
  const [user, setUser] = useState<string | null>(null);
  const [page, setPage] = useState<Page>("dashboard");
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

  if (!user) {
    return <AuthPortal onLoggedIn={(email) => setUser(email)} />;
  }

  return (
    <Layout page={page} onNavigate={setPage}>
      {page === "dashboard" && <Dashboard onSimulate={runSample} decision={decision} error={error} loading={loading} />}
      {page === "applications" && <Applications />}
      {page === "roles" && <Roles />}
      {page === "audit" && <Audit />}
      {page === "policy" && <PolicyStudio />}
      {page === "groups" && <Groups />}
      {page === "grants" && <Grants />}
      {page === "requests" && <AccessRequests />}
      {page === "simulator" && <Dashboard onSimulate={runSample} decision={decision} error={error} loading={loading} />}
    </Layout>
  );
}