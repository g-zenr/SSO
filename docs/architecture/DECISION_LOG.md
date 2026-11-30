# Decision Log (ADRs index)

Decisions are recorded as numbered ADRs in `docs/adr/`. Summary:

| ADR | Decision | Status |
|-----|----------|--------|
| 0001 | Use Supabase Auth as credential authority; no local password storage | Accepted |
| 0002 | Use Supabase built-in OAuth 2.1/OIDC provider (auth.oauth_* tables present); no homemade OAuth server | Accepted |
| 0003 | Modular monolith (Go) over microservices | Accepted |
| 0004 | Embedded OPA (Rego) for ABAC; typed policy compilation, no tenant-authored raw Rego | Accepted |
| 0005 | Private schemas (iam/authz/policy/governance/audit/integration) + restricted runtime role + RLS | Accepted |
| 0006 | Hosted schema changes only via committed migrations applied through Supabase MCP | Accepted |
| 0007 | Local disposable Postgres (Docker) for destructive/concurrency/perf tests; hosted = smoke only | Accepted |