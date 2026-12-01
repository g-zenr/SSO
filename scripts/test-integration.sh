#!/usr/bin/env sh
# Real pgx integration tests against a disposable Postgres, run as the restricted
# sso_runtime role. Hosted is NEVER targeted. Requires: docker.
set -e
export MSYS_NO_PATHCONV=1
REPO="$(cd "$(dirname "$0")/.." && pwd)"
NET="sso-int-net"
PG="sso-int-pg"
GO_IMAGE="${GO_IMAGE:-golang:1.27-alpine}"

docker network create "$NET" >/dev/null 2>&1 || true
docker rm -f "$PG" >/dev/null 2>&1 || true
docker run -d --name "$PG" --network "$NET" -e POSTGRES_PASSWORD=test -e POSTGRES_DB=postgres postgres:17 >/dev/null

echo "waiting for postgres..."
i=0
until docker exec "$PG" pg_isready -U postgres >/dev/null 2>&1; do
  i=$((i+1)); [ $i -gt 30 ] && { echo "postgres not ready"; exit 1; }
  sleep 1
done

# Windows path -> docker mount form
if command -v cygpath >/dev/null 2>&1; then REPO_WIN="$(cygpath -w "$REPO")"; else REPO_WIN="$REPO"; fi

docker run --rm --network "$NET" \
  -v "${REPO_WIN}:/app" \
  -v sso-gomod:/go/pkg/mod -v sso-gocache:/root/.cache/go-build \
  -w /app -e GOFLAGS=-mod=mod \
  -e TEST_ADMIN_URL="postgresql://postgres:test@${PG}:5432/postgres" \
  -e TEST_RUNTIME_URL="postgresql://sso_runtime:runtime@${PG}:5432/postgres" \
  -e TEST_REPO_ROOT="/app" \
  "$GO_IMAGE" sh -c "go test -tags=integration -v ./internal/integration/..."

docker rm -f "$PG" >/dev/null 2>&1 || true
docker network rm "$NET" >/dev/null 2>&1 || true
echo "INTEGRATION TESTS DONE"