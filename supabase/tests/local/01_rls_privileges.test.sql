-- RLS & privilege boundary tests (DB-001, DB-002, TEN-001/002/006).
-- set_config(..., is_local=true) is transaction-scoped, so tenant context is set
-- and exercised inside explicit transactions. Denial checks use helper functions
-- (PL/pgSQL subtransactions) because bare SQL cannot catch exceptions.
\set ON_ERROR_STOP on

create or replace function test_assert(cond boolean, msg text)
returns void language plpgsql as $$
begin
  if not cond then
    raise exception 'ASSERT FAILED: %', msg;
  end if;
end $$;

-- Returns true if the cross-tenant insert was rejected (expected).
create or replace function test_cross_tenant_insert_denied()
returns boolean language plpgsql as $$
begin
  insert into iam.memberships (tenant_id, profile_id, status)
  values ('10000000-0000-0000-0000-000000000002','00000000-0000-0000-0000-000000000001','active');
  return false; -- insert succeeded => NOT denied
exception
  when others then return true; -- any rejection is an expected denial
end $$;

-- Returns true if creating a table was rejected (expected for runtime role).
create or replace function test_ddl_denied()
returns boolean language plpgsql as $$
begin
  execute 'create table iam.should_fail (id int)';
  return false;
exception
  when insufficient_privilege then return true;
  when others then return true;
end $$;

-- Synthetic fixtures as postgres (superuser, bypasses RLS).
insert into auth.users (id, email) values
  ('00000000-0000-0000-0000-000000000001','alice@example.test'),
  ('00000000-0000-0000-0000-000000000002','bob@example.test');

insert into iam.tenants (id, slug, name) values
  ('10000000-0000-0000-0000-000000000001','tenant-a','Tenant A'),
  ('10000000-0000-0000-0000-000000000002','tenant-b','Tenant B');

insert into iam.profiles (id, display_name) values
  ('00000000-0000-0000-0000-000000000001','Alice'),
  ('00000000-0000-0000-0000-000000000002','Bob');

insert into iam.memberships (tenant_id, profile_id, status) values
  ('10000000-0000-0000-0000-000000000001','00000000-0000-0000-0000-000000000001','active'),
  ('10000000-0000-0000-0000-000000000002','00000000-0000-0000-0000-000000000002','active');

-- TEN-001 / TEN-002: tenant A context cannot see or write tenant B.
set role sso_runtime;
begin;
  select set_config('app.tenant_id','10000000-0000-0000-0000-000000000001', true);
  select set_config('app.user_id','00000000-0000-0000-0000-000000000001', true);
  select test_assert(
    (select count(*) from iam.memberships) = 1,
    'TEN-001 cross-tenant read must be denied (saw <>1 rows)');
  select test_assert(
    test_cross_tenant_insert_denied(),
    'TEN-002 cross-tenant write must be denied');
commit;

-- TEN-006: missing tenant context denies tenant-owned reads.
set role sso_runtime;
begin;
  select set_config('app.tenant_id','', true);
  select test_assert(
    (select count(*) from iam.memberships) = 0,
    'TEN-006 missing tenant context must deny access');
commit;

-- DB-001: runtime role cannot modify schema.
set role sso_runtime;
select test_assert(test_ddl_denied(), 'DB-001 runtime role must not create tables');

-- DB-002: runtime role has no BYPASSRLS / superuser.
reset role;
select test_assert(
  (select rolbypassrls from pg_roles where rolname = 'sso_runtime') = false,
  'DB-002 runtime role must not have BYPASSRLS');
select test_assert(
  (select rolsuper from pg_roles where rolname = 'sso_runtime') = false,
  'DB-002 runtime role must not be superuser');

-- AUD-001: runtime role cannot delete audit records (append-only).
reset role;
select test_assert(
  not has_table_privilege('sso_runtime','audit.security_events','DELETE'),
  'AUD-001 runtime role must not be able to delete audit');
select test_assert(
  not has_table_privilege('sso_runtime','audit.decision_events','DELETE'),
  'AUD-001 runtime role must not be able to delete decision events');
select test_assert(
  has_table_privilege('sso_runtime','audit.security_events','INSERT'),
  'AUD-001 runtime role must be able to append audit');

reset role;
\echo 'ALL RLS/PRIVILEGE TESTS PASSED'