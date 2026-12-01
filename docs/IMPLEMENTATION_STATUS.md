# Implementation Status

Stable task IDs. States: NOT_STARTED · IN_PROGRESS · IMPLEMENTED · VERIFIED · BLOCKED.
IMPLEMENTED ≠ VERIFIED. VERIFIED requires reproducible acceptance evidence.

| ID | Phase | Task | State | Evidence |
|----|-------|------|-------|----------|
| ENV-00 | 00 | Environment & tooling verification | VERIFIED | PROVIDER_CAPABILITIES.md |
| ENV-01 | 00 | Git ignore rules verified | VERIFIED | git check-ignore |
| ENV-02 | 00 | .env.example sanitized | VERIFIED | file present |
| MCP-00 | 00 | Supabase MCP connectivity + project match | VERIFIED | list_projects ref match |
| MCP-01 | 00 | Scope MCP to project read-only | VERIFIED | URL project_ref+read_only |
| DB-01 | 03 | Version-controlled migrations (0001-0008) | VERIFIED | local apply clean |
| DB-02 | 03 | Restricted runtime role + RLS | VERIFIED | test-db.sh |
| DB-03 | 03 | Apply migrations to hosted via MCP | VERIFIED | 5 migrations, 21 tables RLS |
| DB-04 | 03 | Real pgx integration (restricted role) | VERIFIED | test-integration.sh 7 pass |
| DB-05 | 03 | Production pgx wiring (DATABASE_URL) | VERIFIED | cmd/api/repos.go |
| P0 | 02 | Remove unsafe DB fallback; fail-safe startup | VERIFIED | repos_test.go 5 pass |
| P1 | 03 | Persistent repos all domains | VERIFIED | integration 7 pass |
| FOUND-01 | 01 | Agentic knowledge base | VERIFIED | knowledge-check |
| FOUND-02 | 01 | Ledgers | VERIFIED | these files |
| REPO-01 | 02 | Repo & app foundation | VERIFIED | platform tests |
| ID-01 | 04 | Identity lifecycle (Supabase Auth) | VERIFIED | identity tests |
| OIDC-01 | 05 | OIDC token validation profiles | VERIFIED | oidc tests |
| AUTH-01 | 05 | OIDC/SSO (auth-code+PKCE, consent) | VERIFIED | sso tests |
| AUTHZ-01 | 10 | Authorization API + OpenAPI | VERIFIED | http_test + openapi |
| AUTHZ-02 | 09 | Batch authorization | VERIFIED | batch_test |
| TEN-01 | 06 | Multi-tenancy service + API | VERIFIED | tenants tests |
| APP-01 | 07 | Application registry | VERIFIED | applications tests |
| RBAC-01 | 08 | Granular RBAC | VERIFIED | rbac tests |
| ABAC-01 | 09 | ABAC/ReBAC via OPA + resolver | VERIFIED | opa + resolver tests |
| POL-01 | 10 | Policy Studio | VERIFIED | policy tests |
| ORG-01 | 06 | Organizations/departments/groups | VERIFIED | orgs tests |
| SES-01 | 11 | Sessions + revocation | VERIFIED | sessions tests |
| GOV-01 | 13 | Governance + audit search | VERIFIED | governance + audit tests |
| GOV-02 | 13 | Access reviews | VERIFIED | review_test |
| BAK-01 | 16 | Backup & restoration executed | VERIFIED | backup-restore-test.sh |
| SDK-01 | 14 | Go + TypeScript SDKs | VERIFIED | sdk tests |
| SDK-02 | 14 | Python SDK | VERIFIED | 6 pytest |
| FE-01 | 12 | React console (8 admin screens) | IMPLEMENTED | web typecheck+build |
| QA-01 | 15 | Test architecture + Playwright | VERIFIED | 14 E2E API |
| SEC-01 | 16 | Security/perf audit | VERIFIED | gitleaks 0, govulncheck 0 |
| CI-01 | 17 | CI/CD | IMPLEMENTED | ci.yml; not run (no main) |
| P2 | 05 | Local Supabase SSO | BLOCKED | CLI/local stack pending |
| P3 | 12 | Full frontend portals | PARTIAL | identity/account pending provider |
| P4 | 15 | Browser E2E (42) | PARTIAL | 14 API; browser blocked |
| P5 | 15 | Agentic testing executed | IMPLEMENTED | skill+loop |

## External blockers
- Hosted DB credential rotation (direct DATABASE_URL).
- Hosted SMTP; local Supabase stack for browser SSO/registration/MFA.
- Remote main branch init + PR (owner authorization; gh CLI unavailable).
- Provider-dependent browser journeys.