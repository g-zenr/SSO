# Test Status

| Layer | Command | Status | Notes |
|-------|---------|--------|-------|
| go-unit | `scripts/tasks.sh test` | VERIFIED | 18 packages pass |
| go-race | `scripts/tasks.sh test-race` | VERIFIED | all pass, CGO+musl |
| go-fuzz | `scripts/tasks.sh test-fuzz` | VERIFIED | FuzzEvaluate 2.25M execs |
| db-rls | `scripts/tasks.sh test-db` | VERIFIED | DB-001/002, TEN-001/002/006, AUD-001 |
| pgtap | - | NOT_STARTED | RLS covered via SQL asserts |
| opa | `scripts/tasks.sh test-policy` | VERIFIED | authorization + policy |
| contract | `scripts/tasks.sh test-contract` | VERIFIED | openapi valid |
| fe-vitest | `scripts/tasks.sh test-web` | VERIFIED | web 2 + ts-sdk 3 |
| e2e-playwright | `scripts/tasks.sh test-e2e` | PARTIAL | 6 API journeys pass (Chromium) |
| a11y | - | NOT_STARTED | axe not yet integrated |
| security-regression | gitleaks+govulncheck | VERIFIED | 0 leaks, 0 vulns |
| perf | k6 + pgx latency | VERIFIED | authz p95 2.44ms, OPA 0.023ms, DB get p95 0.50ms |
| backup-restore | scripts/backup-restore-test.sh | VERIFIED | schema/records/RLS/privs restored |
| pgx-integration | scripts/test-integration.sh | VERIFIED | RLS cross-tenant under sso_runtime |
| resilience | - | PARTIAL | resolution-failure deny covered |
| backup-restore | runbook | VERIFIED | scripts/backup-restore-test.sh executed |
| pgx-integration | scripts/test-integration.sh | VERIFIED | 3 tests, RLS under restricted role |

No test marked passed without evidence. Coverage is supplementary, not proof.