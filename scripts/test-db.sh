#!/usr/bin/env sh
# Apply local test migrations to a disposable Postgres container and run RLS tests.
# Hosted project is NEVER targeted (ENV-003). Requires: docker.
set -e
CONTAINER="${PG_CONTAINER:-sso-pg-test}"
IMAGE="${PG_IMAGE:-postgres:17}"
REPO="$(cd "$(dirname "$0")/.." && pwd)"

docker rm -f "$CONTAINER" >/dev/null 2>&1 || true
docker run -d --name "$CONTAINER" -e POSTGRES_PASSWORD=test -e POSTGRES_DB=postgres \
  -p 55432:5432 "$IMAGE" >/dev/null

echo "waiting for postgres..."
i=0
until docker exec "$CONTAINER" pg_isready -U postgres >/dev/null 2>&1; do
  i=$((i+1)); [ $i -gt 30 ] && { echo "postgres not ready"; exit 1; }
  sleep 1
done

apply() { docker exec -i "$CONTAINER" psql -U postgres -d postgres -v ON_ERROR_STOP=1 -f - < "$1"; }

for f in \
  supabase/tests/local/00_auth_stub.sql \
  supabase/migrations/0001_init_schemas_roles_tenant_context.sql \
  supabase/migrations/0002_iam_identity_tenancy.sql \
  supabase/migrations/0003_iam_applications.sql \
  supabase/migrations/0004_authz_rbac.sql \
  supabase/migrations/0005_policy_audit.sql ; do
  echo "apply $f"
  apply "$REPO/$f"
done

echo "run RLS/privilege tests"
apply "$REPO/supabase/tests/local/01_rls_privileges.test.sql"
echo "LOCAL DB TESTS PASSED"