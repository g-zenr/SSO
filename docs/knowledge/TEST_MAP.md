# Test Map

| Layer | Command | Location |
|-------|---------|----------|
| Go unit | `task test` | `internal/**/*_test.go` |
| Go race | `task test-race` | same, `-race` |
| Go fuzz | `go test -fuzz` | `*_test.go` Fuzz funcs |
| DB/RLS | `task test-db` | `supabase/tests`, local Postgres |
| pgTAP | `task test-db` | `supabase/tests/*.pg.test.sql` |
| OPA | `task test-policy` | `policies/**/*_test.rego` |
| Contract | `task test-contract` | `tests/contract` vs `api/openapi.yaml` |
| Frontend | `task test` (web) | `web/src/**/*.test.tsx` |
| E2E | `task test-e2e` | `tests/e2e`, `specs/` |
| A11y | axe in E2E | `tests/e2e` |
| Security | `task test-security` | gitleaks/govulncheck/semgrep/trivy |
| Perf | `task test-performance` | k6 `tests/perf` |

Commands documented only after implemented & tested (see IMPLEMENTATION_STATUS).