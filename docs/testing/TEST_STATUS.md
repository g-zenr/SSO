# Test Status

Layers: go-unit, go-race, go-fuzz, db-rls, pgtap, opa, contract, fe-vitest, e2e-playwright, a11y, security-regression, perf, resilience, backup-restore.

| Layer | Command | Status | Notes |
|-------|---------|--------|-------|
| go-unit | `scripts/go.sh test ./...` | VERIFIED | platform+authz pass in golang:1.27 container |
| go-race | `scripts/go.sh test -race ./...` | VERIFIED | all pkgs pass with CGO+musl-dev |
| db-rls | `scripts/test-db.sh` | VERIFIED | DB-001/002, TEN-001/002/006 pass |
| opa | `task test-policy` | NOT_STARTED | |
| contract | `task test-contract` | NOT_STARTED | |
| e2e | `task test-e2e` | NOT_STARTED | Playwright + local Supabase |
| security | `task test-security` | IN_PROGRESS | gitleaks clean (tree+history); govulncheck/semgrep/trivy pending |

No test is marked passed without recorded evidence. Coverage targets are goals, not proof.