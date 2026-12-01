# Test Status

| Layer | Command | Status | Notes |
|-------|---------|--------|-------|
| go-unit | `scripts/tasks.sh test` | VERIFIED | 19 packages pass (incl cmd/api P0) |
| go-race | `scripts/tasks.sh test-race` | VERIFIED | all pass, CGO+musl |
| go-fuzz | `scripts/tasks.sh test-fuzz` | VERIFIED | FuzzEvaluate 2.25M execs |
| db-rls | `scripts/tasks.sh test-db` | VERIFIED | DB-001/002, TEN-001/002/006, AUD-001 |
| pgx-integration | `scripts/test-integration.sh` | VERIFIED | 7 tests under sso_runtime (orgs/policy/audit/sessions/apps/rbac) |
| pgtap | - | NOT_STARTED | RLS covered via SQL asserts |
| opa | `scripts/tasks.sh test-policy` | VERIFIED | authorization + policy |
| contract | `scripts/tasks.sh test-contract` | VERIFIED | openapi valid |
| fe-vitest | `scripts/tasks.sh test-web` | VERIFIED | web 2 + ts-sdk 3 + py 6 |
| e2e-api | `scripts/tasks.sh test-e2e` | VERIFIED | 14 API journeys (Chromium) |
| e2e-browser | - | BLOCKED | needs local Supabase + web server |
| a11y | - | NOT_STARTED | axe not yet integrated |
| security | gitleaks+govulncheck | VERIFIED | 0 leaks, 0 vulns |
| perf | k6 + pgx latency | VERIFIED | authz p95 2.44ms, OPA 0.023ms, DB get p95 0.50ms |
| backup-restore | scripts/backup-restore-test.sh | VERIFIED | schema/records/RLS/privs restored |
| P0-fallback | cmd/api/repos_test.go | VERIFIED | 5 failure-mode regressions |

Classification: UNIT / API-INTEGRATION / DATABASE-INTEGRATION / BROWSER-E2E / A11Y / HOSTED-SMOKE.
No test marked passed without evidence. Coverage is supplementary, not proof.