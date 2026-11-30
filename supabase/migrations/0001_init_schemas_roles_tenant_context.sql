-- 0001_init_schemas_roles_tenant_context.sql
-- Creates private application schemas, the restricted runtime role, a
-- transaction-local tenant context helper, and shared trigger infrastructure.
-- Additive and idempotent where safe. Applied via Supabase MCP as postgres.

create schema if not exists iam;
create schema if not exists authz;
create schema if not exists policy;
create schema if not exists governance;
create schema if not exists audit;
create schema if not exists integration;

-- ---------------------------------------------------------------------------
-- Restricted runtime role (DB-001, DB-002): non-superuser, no BYPASSRLS,
-- cannot create/modify schema, cannot manage roles. DML only on granted objects.
-- Supabase's default `authenticated`/`anon` are not used for server-side access.
-- ---------------------------------------------------------------------------
do $$
begin
  if not exists (select 1 from pg_roles where rolname = 'sso_runtime') then
    create role sso_runtime nologin noinherit;
  end if;
end $$;

-- Ensure the runtime role is locked down even if it pre-existed.
alter role sso_runtime with nologin noinherit nobypassrls nocreatedb nocreaterole;

-- ---------------------------------------------------------------------------
-- Transaction-local tenant context (TEN-004, TEN-006).
-- Accessors never trust client input directly; the application sets the GUC
-- inside the same transaction that performs the query. Missing context => NULL
-- => RLS denies tenant-owned rows.
-- ---------------------------------------------------------------------------
create or replace function iam.current_tenant_id()
returns uuid
language sql
stable
as $$
  select nullif(current_setting('app.tenant_id', true), '')::uuid;
$$;

create or replace function iam.current_user_id()
returns uuid
language sql
stable
as $$
  select nullif(current_setting('app.user_id', true), '')::uuid;
$$;

-- Guard: reject attempts to set context to a non-uuid value early.
create or replace function iam.assert_valid_tenant_context()
returns void
language plpgsql
as $$
declare v text := current_setting('app.tenant_id', true);
begin
  if v is not null and v <> '' then
    perform v::uuid;
  end if;
end $$;

revoke all on function iam.current_tenant_id() from public;
revoke all on function iam.current_user_id() from public;
revoke all on function iam.assert_valid_tenant_context() from public;

-- The runtime role must be able to evaluate the context accessors used by RLS
-- policies. They read only transaction-local settings; no information leak.
grant execute on function iam.current_tenant_id() to sso_runtime;
grant execute on function iam.current_user_id() to sso_runtime;

comment on schema iam is 'Identity, tenants, orgs, groups, applications (private)';
comment on schema authz is 'RBAC/ABAC/ReBAC authorization data (private)';
comment on schema policy is 'Policy drafts, versions, publications (private)';
comment on schema governance is 'Access requests, approvals, reviews (private)';
comment on schema audit is 'Append-only audit and decision events (private)';
comment on schema integration is 'Webhooks and outbox events (private)';