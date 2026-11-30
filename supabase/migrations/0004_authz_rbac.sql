-- 0004_authz_rbac.sql
-- RBAC: roles, permission catalog, role_permissions, role_assignments, grants.
-- Permission dimensions: tenant -> application -> module -> resource -> action
--   -> resource instance -> scope -> conditions.
-- Scopes: SELF, ASSIGNED, TEAM, DEPARTMENT, BRANCH, ORGANIZATION, TENANT,
--   RESOURCE, PLATFORM (restricted).

create table if not exists authz.permissions (
  id          uuid primary key default gen_random_uuid(),
  key         text not null unique,           -- e.g. "directory.employee.read"
  module      text not null,
  resource    text not null,
  action      text not null,
  description text,
  is_guardrail boolean not null default false -- platform security control, non-editable
);

create table if not exists authz.roles (
  id          uuid primary key default gen_random_uuid(),
  tenant_id   uuid references iam.tenants(id) on delete cascade, -- NULL = system role
  key         text not null,
  name        text not null,
  is_system   boolean not null default false,
  created_at  timestamptz not null default now(),
  unique (tenant_id, key)
);
create index if not exists idx_roles_tenant on authz.roles(tenant_id);

create table if not exists authz.role_permissions (
  role_id       uuid not null references authz.roles(id) on delete cascade,
  permission_id uuid not null references authz.permissions(id) on delete cascade,
  effect        text not null default 'allow' check (effect in ('allow','deny')),
  primary key (role_id, permission_id)
);

-- Scoped role assignments to a profile within a tenant.
create table if not exists authz.role_assignments (
  id          uuid primary key default gen_random_uuid(),
  tenant_id   uuid not null references iam.tenants(id) on delete cascade,
  role_id     uuid not null references authz.roles(id) on delete cascade,
  profile_id  uuid not null references iam.profiles(id) on delete cascade,
  scope       text not null default 'TENANT'
              check (scope in ('SELF','ASSIGNED','TEAM','DEPARTMENT','BRANCH','ORGANIZATION','TENANT','RESOURCE','PLATFORM')),
  scope_ref   uuid,
  granted_by  uuid references iam.profiles(id) on delete set null,
  created_at  timestamptz not null default now(),
  unique (tenant_id, role_id, profile_id, scope, scope_ref)
);
create index if not exists idx_role_assignments_profile on authz.role_assignments(profile_id);
create index if not exists idx_role_assignments_tenant on authz.role_assignments(tenant_id);

-- Direct grants with optional expiry and conditions (RBAC-004 expiry).
create table if not exists authz.grants (
  id          uuid primary key default gen_random_uuid(),
  tenant_id   uuid not null references iam.tenants(id) on delete cascade,
  permission_id uuid not null references authz.permissions(id) on delete cascade,
  profile_id  uuid not null references iam.profiles(id) on delete cascade,
  effect      text not null default 'allow' check (effect in ('allow','deny')),
  scope       text not null default 'RESOURCE'
              check (scope in ('SELF','ASSIGNED','TEAM','DEPARTMENT','BRANCH','ORGANIZATION','TENANT','RESOURCE','PLATFORM')),
  scope_ref   uuid,
  expires_at  timestamptz,
  granted_by  uuid references iam.profiles(id) on delete set null,
  created_at  timestamptz not null default now()
);
create index if not exists idx_grants_profile on authz.grants(profile_id);
create index if not exists idx_grants_tenant on authz.grants(tenant_id);

alter table authz.permissions       enable row level security;
alter table authz.roles             enable row level security;
alter table authz.role_permissions  enable row level security;
alter table authz.role_assignments  enable row level security;
alter table authz.grants            enable row level security;

-- Permission catalog is globally readable (guardrails + catalog), not tenant-owned.
create policy permissions_read on authz.permissions for select to sso_runtime using (true);

-- Roles: system roles (tenant_id NULL) readable by all; tenant roles isolated.
create policy roles_isolation on authz.roles for all to sso_runtime
  using (tenant_id is null or tenant_id = iam.current_tenant_id())
  with check (tenant_id = iam.current_tenant_id() and is_system = false);

create policy role_permissions_isolation on authz.role_permissions for all to sso_runtime
  using (exists (select 1 from authz.roles r where r.id = role_permissions.role_id
                 and (r.tenant_id is null or r.tenant_id = iam.current_tenant_id())))
  with check (exists (select 1 from authz.roles r where r.id = role_permissions.role_id
                 and r.tenant_id = iam.current_tenant_id()));

create policy role_assignments_isolation on authz.role_assignments for all to sso_runtime
  using (tenant_id = iam.current_tenant_id())
  with check (tenant_id = iam.current_tenant_id());

create policy grants_isolation on authz.grants for all to sso_runtime
  using (tenant_id = iam.current_tenant_id())
  with check (tenant_id = iam.current_tenant_id());

grant usage on schema authz to sso_runtime;
grant select on authz.permissions to sso_runtime;
grant select, insert, update, delete on
  authz.roles, authz.role_permissions, authz.role_assignments, authz.grants to sso_runtime;