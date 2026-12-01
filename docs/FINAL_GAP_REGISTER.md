# Final Gap Register

Stable task IDs. States: NOT_STARTED · IN_PROGRESS · IMPLEMENTED · VERIFIED · BLOCKED.
Only genuine external dependencies may be BLOCKED.

| ID | Requirement | Acceptance | Deps | Tests | State |
|----|-------------|-----------|------|-------|-------|
| P0 | Remove unsafe DB fallback | prod requires DATABASE_URL; no memory fallback; verified pool; readiness; safe shutdown | none | cmd/api/repos_test.go (5) | VERIFIED |
| P1 | Persistent repos all domains | pgx for tenants/apps/rbac/orgs/policy/audit/governance/sessions; RLS; restart persistence | local Postgres | internal/integration (7) | VERIFIED |
| P6 | Supabase MCP security | project-scoped read-only MCP | none | config | VERIFIED |
| GAP-PY | Python SDK | typed models, batch, timeout, fail-closed, packaging, tests | none | sdk/python (6) | VERIFIED |
| GAP-BAK | Backup/restore executed | dump→restore→verify | local Postgres | backup-restore-test.sh | VERIFIED |
| GAP-AUTHZ | Batch authz | batch endpoint, per-item fail-closed | none | authorization/batch_test.go | VERIFIED |
| GAP-REV | Access reviews | review campaign create/complete | none | governance/review_test.go | VERIFIED |
| GAP-PERF | DB-backed perf | pgx get p95; full authz path | local Postgres | integration/latency_test.go | PARTIAL (get p95 0.50ms) |
| GAP-E2E | 42 browser journeys | browser E2E + a11y + mobile | local Supabase + web | tests/e2e (14 API) | PARTIAL (14 API VERIFIED; browser BLOCKED on local Supabase) |
| GAP-FE | Full frontend portals | identity/account/admin/developer | provider login | web (8 screens) | PARTIAL (8 admin screens; identity/account pending provider) |
| P2 | Local Supabase SSO | local stack + browser SSO | Docker + CLI | - | PARTIAL (stack up; Auth+OIDC+Mailpit+user-reg verified; browser flow pending) |
| P5 | Agentic testing executed | planner→...→reviewer evidence | running app | specs/ | IMPLEMENTED (skill+loop) |

## Genuine external blockers
- Hosted DB credential rotation, hosted SMTP, local Supabase stack for browser SSO.
- Provider-dependent browser journeys (registration/login/MFA/OIDC).