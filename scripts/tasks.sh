#!/usr/bin/env sh
# Unified task runner (Windows/Git Bash + Docker). Commands mirror the master
# directive. Only implemented commands are documented; others report NOT_STARTED.
# Usage: scripts/tasks.sh <command>
set -e
REPO="$(cd "$(dirname "$0")/.." && pwd)"
# Prevent MSYS/Git-Bash from rewriting container paths like /app.
export MSYS_NO_PATHCONV=1
# Docker Desktop wants a Windows-form path for bind mounts.
if command -v cygpath >/dev/null 2>&1; then REPO_WIN="$(cygpath -w "$REPO")"; else REPO_WIN="$REPO"; fi
GO_IMAGE="${GO_IMAGE:-golang:1.27-alpine}"
PG_CONTAINER="${PG_CONTAINER:-sso-pg-test}"

go_run() {
  docker run --rm -v "${REPO_WIN}:/app" \
    -v sso-gomod:/go/pkg/mod -v sso-gocache:/root/.cache/go-build \
    -w /app -e GOFLAGS=-mod=mod \
    ${CGO:+-e CGO_ENABLED=1} "$GO_IMAGE" sh -c "$1"
}

cmd="${1:-help}"
case "$cmd" in
  bootstrap) echo "See README; Go via official zip, deps via docker" ;;
  dev) echo "API: scripts/tasks.sh api  |  Web: cd web && npm run dev" ;;
  api) go_run "go run ./cmd/api" ;;
  lint) go_run "go vet ./..." ;;
  test) go_run "go test ./..." ;;
  test-race) CGO=1 go_run "apk add --no-cache gcc musl-dev >/dev/null 2>&1 && go test -race ./..." ;;
  test-db) "$REPO/scripts/test-db.sh" ;;
  test-policy) go_run "go test ./internal/authorization/... ./internal/policy/..." ;;
  test-fuzz) go_run "go test -run=^\$ -fuzz=FuzzEvaluate -fuzztime=10s ./internal/policy/..." ;;
  test-contract) npx --yes @apidevtools/swagger-cli validate "$REPO/api/openapi.yaml" ;;
  test-web) (cd "$REPO/web" && npm run typecheck && npm test) ;;
  test-e2e) npx playwright test ;;
  test-security) echo "gitleaks + govulncheck (run via docker); see docs/security/FINDINGS.md" ;;
  test-performance) echo "NOT_STARTED: k6 pending" ;;
  knowledge-check) "$REPO/scripts/knowledge-check.sh" ;;
  verify) "$REPO/scripts/tasks.sh" lint; "$REPO/scripts/tasks.sh" test; "$REPO/scripts/tasks.sh" test-db; "$REPO/scripts/knowledge-check.sh" ;;
  release-check) echo "NOT_STARTED" ;;
  help|*) echo "commands: bootstrap dev api lint test test-race test-db test-policy test-contract test-web test-e2e test-security test-performance knowledge-check verify release-check" ;;
esac