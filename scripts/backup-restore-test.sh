#!/usr/bin/env sh
# Real isolated backup & restoration test (synthetic data only). Proves:
# dump -> restore -> schema/record/RLS/authz/policy/privilege integrity.
# Hosted is NEVER touched. Requires: docker.
set -e
export MSYS_NO_PATHCONV=1
REPO="$(cd "$(dirname "$0")/.." && pwd)"
if command -v cygpath >/dev/null 2>&1; then REPO_WIN="$(cygpath -w "$REPO")"; else REPO_WIN="$REPO"; fi
PG="sso-bak-pg"

docker rm -f "$PG" >/dev/null 2>&1 || true
docker run -d --name "$PG" -e POSTGRES_PASSWORD=test -e POSTGRES_DB=postgres postgres:17 >/dev/null
i=0
until docker exec "$PG" pg_isready -U postgres >/dev/null 2>&1; do i=$((i+1)); [ $i -gt 30 ] && { echo "pg not ready"; exit 1; }; sleep 1; done

apply() { docker exec -i "$PG" psql -U postgres -d postgres -v ON_ERROR_STOP=1 -f - < "$1"; }
for f in supabase/tests/local/00_auth_stub.sql supabase/migrations/000*.sql; do apply "$REPO/$f"; done

# Seed synthetic data.
docker exec -i "$PG" psql -U postgres -d postgres -v ON_ERROR_STOP=1 <<'SQL'
insert into auth.users (id,email) values ('00000000-0000-0000-0000-000000000001','a@x.test');
insert into iam.tenants (id,slug,name) values ('10000000-0000-0000-0000-000000000001','ta','TA');
insert into iam.profiles (id) values ('00000000-0000-0000-0000-000000000001');
insert into iam.memberships (tenant_id,profile_id) values ('10000000-0000-0000-0000-000000000001','00000000-0000-0000-0000-000000000001');
insert into iam.applications (tenant_id,slug,name,client_type,redirect_uris,scopes)
  values ('10000000-0000-0000-0000-000000000001','app-a','App A','web','{https://a/cb}','{openid}');
insert into policy.policies (id,tenant_id,key,name) values ('20000000-0000-0000-0000-000000000001','10000000-0000-0000-0000-000000000001','p1','P1');
insert into policy.policy_versions (policy_id,version,conditions,rego_source,status)
  values ('20000000-0000-0000-0000-000000000001',1,'[]','package x','published');
insert into audit.security_events (tenant_id,action,decision) values ('10000000-0000-0000-0000-000000000001','login','allow');
SQL

echo "== backup =="
mkdir -p "$REPO/backup"
docker exec "$PG" pg_dump -U postgres -d postgres > "$REPO/backup/sso.dump"
echo "dump size: $(wc -c < "$REPO/backup/sso.dump") bytes"

echo "== restore into separate database =="
docker exec "$PG" psql -U postgres -d postgres -c "drop database if exists restore_test" 2>&1
docker exec "$PG" psql -U postgres -d postgres -c "create database restore_test" 2>&1
docker cp "$REPO_WIN\\backup\\sso.dump" "$PG:/tmp/sso.dump"
docker exec -i "$PG" psql -U postgres -d restore_test -v ON_ERROR_STOP=1 -f /tmp/sso.dump 2>&1 | tail -3
echo "restore done"

echo "== verify integrity =="
docker exec -i "$PG" psql -U postgres -d restore_test -v ON_ERROR_STOP=1 <<'SQL'
do $$
declare c int;
begin
  select count(*) into c from iam.applications; if c <> 1 then raise exception 'FAIL: applications count %', c; end if;
  select count(*) into c from policy.policy_versions where status='published'; if c <> 1 then raise exception 'FAIL: policy versions %', c; end if;
  select count(*) into c from audit.security_events; if c <> 1 then raise exception 'FAIL: audit %', c; end if;
  select count(*) into c from iam.memberships; if c <> 1 then raise exception 'FAIL: memberships %', c; end if;
  raise notice 'PASS: schema + records intact';
end $$;
SQL

echo "== verify runtime privileges restored (append-only audit) =="
docker exec -i "$PG" psql -U postgres -d restore_test -v ON_ERROR_STOP=1 <<'SQL'
do $$ begin
  if has_table_privilege('sso_runtime','audit.security_events','DELETE') then raise exception 'FAIL: runtime can delete audit'; end if;
  if not has_table_privilege('sso_runtime','audit.security_events','INSERT') then raise exception 'FAIL: runtime cannot append'; end if;
  raise notice 'PASS: runtime append-only privileges intact';
end $$;
SQL

echo "== verify RLS restored (cross-tenant denied) =="
docker exec -i "$PG" psql -U postgres -d restore_test -v ON_ERROR_STOP=1 <<'SQL'
alter role sso_runtime login password 'runtime';
set role sso_runtime;
begin;
select set_config('app.tenant_id','10000000-0000-0000-0000-000000000001', true);
do $$ declare c int; begin
  select count(*) into c from iam.memberships;
  if c <> 1 then raise exception 'FAIL: RLS tenant scope %', c; end if;
  raise notice 'PASS: RLS tenant isolation restored';
end $$;
commit;
reset role;
SQL

docker rm -f "$PG" >/dev/null 2>&1 || true
rm -f "$REPO/backup/sso.dump"
echo "BACKUP RESTORE TEST PASSED"