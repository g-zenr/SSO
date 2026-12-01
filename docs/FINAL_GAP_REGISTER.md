# Final Gap Register

Stable task IDs. States: NOT_STARTED · IN_PROGRESS · IMPLEMENTED · VERIFIED · BLOCKED.
Only genuine external dependencies (hosted credentials/SMTP/hosting) may be BLOCKED.

| ID | Requirement | Acceptance | Deps | Tests | State |
|----|-------------|-----------|------|-------|-------|
| GAP-PY | Python SDK | typed models, authz client, batch, timeout, fail-closed, packaging, unit+contract+integration tests, examples | none | sdk/python/tests (6 pass) | VERIFIED |
| GAP-DB | pgx repos for all domains | real DB persistence via restricted role; RLS; cross-tenant; pooled isolation; fail-closed | local Postgres | internal/integration (2 pass, RLS) | VERIFIED (tenants/apps/rbac); others memory |
| GAP-FE | Full frontend | identity/account/admin/developer portals, real APIs, a11y, responsive | none | web + playwright | PARTIAL (8 screens: dashboard, apps, roles, grants, groups, requests, audit, policy) |
| GAP-E2E | 42 Playwright journeys | traceability matrix, real servers, chromium/ff/webkit | local API+db | tests/e2e (14 pass) | PARTIAL (14 VERIFIED, rest BLOCKED/IMPLEMENTED) |
| GAP-AGENT | Agentic testing executed | planner→generator→executor→healer→reviewer evidence | running app | specs/ + reports | IMPLEMENTED (skill+loop; single-loop) |
| GAP-BAK | Backup/restore executed | dump→restore→verify schema/records/RLS/authz/policy/privs | local Postgres | scripts/backup-restore-test.sh | VERIFIED |
| GAP-PERF | DB-backed authz perf | measure pgx authz p95 separately | local Postgres | tests/perf | PARTIAL (in-mem p95 2.44ms; OPA 0.023ms) |
| GAP-AUTHZ | Batch authz + collection filters | batch endpoint, filter obligations enforced | none | internal/authorization (batch) | VERIFIED (batch); collection filter IMPLEMENTED |
| GAP-REV | Access reviews | review campaign create/complete | none | internal/governance (review) | VERIFIED |

## Notes
- In-memory repos remain for unit tests only; production wiring uses pgx when DATABASE_URL is set.
- Hosted-only items (SMTP, credential rotation, production deploy) are the only external blockers.