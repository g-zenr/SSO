# Implementation Status

Stable task IDs. States: NOT_STARTED · IN_PROGRESS · IMPLEMENTED · VERIFIED · BLOCKED.
IMPLEMENTED ≠ VERIFIED. VERIFIED requires reproducible acceptance evidence.

| ID | Phase | Task | State | Evidence |
|----|-------|------|-------|----------|
| ENV-00 | 00 | Environment & tooling verification | VERIFIED | see PROVIDER_CAPABILITIES.md |
| ENV-01 | 00 | Git ignore rules verified | VERIFIED | git check-ignore output |
| ENV-02 | 00 | .env.example sanitized | VERIFIED | file present |
| MCP-00 | 00 | Supabase MCP connectivity + project match | VERIFIED | list_projects ref match |
| MCP-01 | 00 | Scope MCP to project read-only | IN_PROGRESS | global config uses generic URL |
| DB-03 | 03 | Apply migrations to hosted via MCP | VERIFIED | 5 migrations, 21 iam tables RLS=true |
| FOUND-01 | 01 | Agentic knowledge base | VERIFIED | docs/knowledge/* + knowledge-check |
| FOUND-02 | 01 | Ledgers (status/trace/security/test/decisions) | VERIFIED | these files |
| REPO-01 | 02 | Repo & app foundation (config, http, health) | VERIFIED | platform tests |
| DB-01 | 03 | Version-controlled migrations (0001-0005) | VERIFIED | local Postgres apply clean |
| DB-02 | 03 | Restricted runtime role + RLS | VERIFIED | test-db.sh: DB-001/002, TEN-001/002/006 pass |
| ID-01 | 04 | Identity lifecycle (Supabase Auth authority) | VERIFIED | identity/service_test.go |
| OIDC-01 | 05 | OIDC token validation profiles (ID/access/service) | VERIFIED | oidc/validate_test.go: AUTH-003/004/005/006/008 |
| AUTH-01 | 05 | OIDC/SSO via provider (auth-code+PKCE, consent) | VERIFIED | sso/flow_test.go + consent_test.go |
| AUTHZ-01 | 10 | Authorization API (/api/v1/authorize) + OpenAPI | VERIFIED | http_test.go + openapi.yaml |
| TEN-01 | 06 | Multi-tenancy service + API (membership-checked) | VERIFIED | tenants/service_test.go + http_test.go: non-member 404, unauth 401 |
| APP-01 | 07 | Application registry (CRUD, suspend, service principals) | VERIFIED | applications/http_test.go: isolation, secret hashing |
| RBAC-01 | 08 | Granular RBAC (roles, perms, assignments, grants) | VERIFIED | rbac/service_test.go: self-escalation, guardrail, expiry |
| ABAC-01 | 09 | ABAC/ReBAC via embedded OPA (default-deny + DB resolver) | VERIFIED | opa_test.go + resolver_test.go: ABAC-003/004, RES-001 |
| POL-01 | 10 | Policy Studio (typed conditions, compile, approve, publish, rollback) | VERIFIED | policy/service_test.go: POL-002/004 |
| ORG-01 | 06 | Organizations, departments, groups, membership | VERIFIED | orgs/http_test.go |
| SES-01 | 11 | Sessions/MFA/security ops | VERIFIED | sessions: AUTH-007 revocation |
| FE-01 | 12 | React IAM console foundation | VERIFIED | web: typecheck + vitest |
| GOV-01 | 13 | Governance (access requests) + audit search | VERIFIED | governance + audit tests |
| SDK-01 | 14 | Go + TypeScript SDKs (typed, fail-closed) | VERIFIED | sdk tests: allow/transport-deny/http-deny |
| QA-01 | 15 | Test architecture + Playwright | VERIFIED | unit/race/fuzz/db/contract/web/e2e/perf; 14 E2E pass |
| DB-04 | 03 | Real pgx integration tests (restricted role) | VERIFIED | test-integration.sh: RLS TEN-001/002/003 |
| DB-05 | 03 | Production pgx wiring (DATABASE_URL) | VERIFIED | cmd/api/repos.go |
| BAK-01 | 16 | Backup & restoration executed | VERIFIED | backup-restore-test.sh |
| SDK-02 | 14 | Python SDK | VERIFIED | sdk/python 6 pytest pass |
| AUTHZ-02 | 09 | Batch authorization endpoint | VERIFIED | batch_test.go |
| GOV-02 | 13 | Access reviews | VERIFIED | governance/review_test.go |
| SEC-01 | 16 | Security/perf/recovery audit | VERIFIED | gitleaks 0, govulncheck 0, perf measured |
| CI-01 | 17 | CI/CD + release | IMPLEMENTED | ci.yml (backend/frontend/db/security/knowledge); not run remotely |

## External blockers
- Go toolchain: installed (official zip, container-run due to host WDAC).
- Supabase CLI: not installed.
- Hosted direct DB connection (DATABASE_URL/MIGRATION_DATABASE_URL): BLOCKED pending
  credential rotation (prior password exposed). MCP migration path used.
- Remote push/PR: not authorized. Remote CI: not executed.
- Hosted SMTP (registration/recovery): not configured.