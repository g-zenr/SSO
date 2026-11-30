# Test Status

Layers: go-unit, go-race, go-fuzz, db-rls, pgtap, opa, contract, fe-vitest, e2e-playwright, a11y, security-regression, perf, resilience, backup-restore.

| Layer | Command | Status | Notes |
|-------|---------|--------|-------|
| go-unit | `task test` | NOT_STARTED | Go installing |
| go-race | `task test-race` | NOT_STARTED | |
| db-rls | `task test-db` | NOT_STARTED | needs local Postgres |
| opa | `task test-policy` | NOT_STARTED | |
| contract | `task test-contract` | NOT_STARTED | |
| e2e | `task test-e2e` | NOT_STARTED | Playwright + local Supabase |
| security | `task test-security` | NOT_STARTED | Gitleaks/govulncheck/Semgrep/Trivy |

No test is marked passed without recorded evidence. Coverage targets are goals, not proof.