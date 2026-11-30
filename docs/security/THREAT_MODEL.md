# Threat Model (STRIDE-informed)

Scope: SSO platform (Go API, React console, Supabase Auth/Postgres, OPA).

## Assets
- Identity credentials (Supabase Auth), tokens, tenant business data, policy
  definitions, audit records, service-principal secrets.

## Trust boundaries
1. Browser ↔ API (untrusted client).
2. API ↔ Supabase Auth (server-side secret).
3. API ↔ Postgres (restricted `sso_runtime` role, RLS).
4. API ↔ OPA (embedded, no network).
5. Outbound webhooks (SSRF risk).

## Threats & mitigations
| ID | Threat | Mitigation |
|----|--------|-----------|
| T1 | Credential stuffing / enumeration | Supabase Auth authority; generic errors; rate limiting |
| T2 | Cross-tenant data access | RLS + server-side membership checks; tenant context per tx |
| T3 | Privilege escalation | No self-escalation; guardrail permissions; scoped assignments |
| T4 | Token misuse (ID token as API cred) | Purpose-specific validation; client binding (AUTH-005/006) |
| T5 | Stale revocation | Documented revocation window; session checks |
| T6 | Policy injection (tenant Rego) | Typed conditions compiled to templates; guardrails immutable |
| T7 | SSRF via webhooks | Egress allowlist; block private/link-local ranges |
| T8 | Secret leakage | Redacting logger; gitleaks; no secrets in bundles/errors |
| T9 | Audit tampering | Append-only grants (no UPDATE/DELETE); documented DBA boundary |
| T10 | Supply chain | Pinned deps/actions; SBOM; govulncheck/Trivy |
| T11 | DoS via policy complexity | Input size/time limits; Rego complexity caps |
| T12 | Agent over-permission | Bounded task packets; read-only reviewers; project-scoped MCP |

## Explicit non-goals (this phase)
- Distributed rate limiting (single-instance only, documented).
- Managed auth recovery guarantees (documented as provider-dependent).