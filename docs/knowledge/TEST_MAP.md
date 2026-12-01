# Test Map

| Layer | Command | Location |
|-------|---------|----------|
| Go unit | `scripts/tasks.sh test` | `internal/**/*_test.go` |
| Go race | `scripts/tasks.sh test-race` | same, `-race` |
| Go fuzz | `scripts/tasks.sh test-fuzz` | `internal/policy/fuzz_test.go` |
| DB/RLS | `scripts/tasks.sh test-db` | `supabase/tests/local/*.test.sql` |
| pgx integration | `scripts/test-integration.sh` | `internal/integration/*_test.go` (build tag) |
| OPA | `scripts/tasks.sh test-policy` | `internal/authorization/*_test.go` |
| Contract | `scripts/tasks.sh test-contract` | `api/openapi.yaml` |
| Frontend | `scripts/tasks.sh test-web` | `web/src/**/*.test.ts(x)` |
| E2E (API) | `scripts/tasks.sh test-e2e` | `tests/e2e/api.spec.ts` |
| Backup | `scripts/backup-restore-test.sh` | `scripts/backup-restore-test.sh` |
| Perf | k6 + integration latency | `tests/perf`, `internal/integration/latency_test.go` |

Commands documented only after implemented & tested (see IMPLEMENTATION_STATUS).