-- 0002_iam_identity_tenancy.sql
-- Tenants, memberships, organizations, departments, groups, profiles.
-- All tenant-owned tables carry tenant_id and enforce RLS using the
-- transaction-local context (iam.current_tenant_id()).

-- Tenants -------------------------------------------------------------------
create table if not exists iam.tenants (
  id          uuid primary key default gen_random_uuid(),
  slug        text not null unique,
  name        text not null,
  status      text not null default 'active' check (status in ('active','suspended','deleted')),
  created_at  timestamptz not null default now(),
  updated_at  timestamptz not null default now()
);

-- Profiles: 1:1 with Supabase Auth users (auth.users.id). Identity key is the
-- immutable provider subject (auth.users.id), never email (ID-01).
create table if not exists iam.profiles (
  id          uuid primary key references auth.users(id) on delete cascade,
  display_name text,
  status      text not null default 'active' check (status in ('active','suspended','deleted')),
  created_at  timestamptz not null default now(),
  updated_at  timestamptz not null default now()
);

-- Memberships bind a profile to a tenant with a tenant-local role.
create table if not exists iam.memberships (
  id          uuid primary key default gen_random_uuid(),
  tenant_id   uuid not null references iam.tenants(id) on delete cascade,
  profile_id  uuid not null references iam.profiles(id) on delete cascade,
  status      text not null default 'active' check (status in ('invited','active','suspended','removed')),
  created_at  timestamptz not null default now(),
  updated_at  timestamptz not null default now(),
  unique (tenant_id, profile_id)
);
create index if not exists idx_memberships_profile on iam.memberships(profile_id);
create index if not exists idx_memberships_tenant on iam.memberships(tenant_id);

-- Organizations / departments / groups (all tenant-scoped) -------------------
create table if not exists iam.organizations (
  id          uuid primary key default gen_random_uuid(),
  tenant_id   uuid not null references iam.tenants(id) on delete cascade,
  name        text not null,
  parent_id   uuid references iam.organizations(id) on delete set null,
  created_at  timestamptz not null default now(),
  unique (tenant_id, name)
);
create index if not exists idx_organizations_tenant on iam.organizations(tenant_id);

create table if not exists iam.departments (
  id            uuid primary key default gen_random_uuid(),
  tenant_id     uuid not null references iam.tenants(id) on delete cascade,
  organization_id uuid references iam.organizations(id) on delete set null,
  name          text not null,
  created_at    timestamptz not null default now(),
  unique (tenant_id, name)
);
create index if not exists idx_departments_tenant on iam.departments(tenant_id);

create table if not exists iam.groups (
  id          uuid primary key default gen_random_uuid(),
  tenant_id   uuid not null references iam.tenants(id) on delete cascade,
  name        text not null,
  created_at  timestamptz not null default now(),
  unique (tenant_id, name)
);
create index if not exists idx_groups_tenant on iam.groups(tenant_id);

create table if not exists iam.group_members (
  group_id    uuid not null references iam.groups(id) on delete cascade,
  profile_id  uuid not null references iam.profiles(id) on delete cascade,
  tenant_id   uuid not null references iam.tenants(id) on delete cascade,
  created_at  timestamptz not null default now(),
  primary key (group_id, profile_id)
);
create index if not exists idx_group_members_tenant on iam.group_members(tenant_id);
create index if not exists idx_group_members_profile on iam.group_members(profile_id);

-- updated_at triggers --------------------------------------------------------
create or replace function iam.touch_updated_at()
returns trigger language plpgsql as $$
begin new.updated_at = now(); return new; end $$;

do $$
declare t text;
begin
  foreach t in array array['tenants','profiles','memberships'] loop
    execute format('drop trigger if exists trg_touch_%1$s on iam.%1$s', t);
    execute format('create trigger trg_touch_%1$s before update on iam.%1$s
      for each row execute function iam.touch_updated_at()', t);
  end loop;
end $$;

-- Row-Level Security --------------------------------------------------------
alter table iam.tenants       enable row level security;
alter table iam.profiles      enable row level security;
alter table iam.memberships   enable row level security;
alter table iam.organizations enable row level security;
alter table iam.departments   enable row level security;
alter table iam.groups        enable row level security;
alter table iam.group_members enable row level security;

-- Tenants: readable when it is the current tenant. Writes are NOT granted to the
-- runtime role at the table level (tenant creation is a platform operation).
create policy tenants_read on iam.tenants for select to sso_runtime
  using (id = iam.current_tenant_id());

-- Generic tenant-scoped read policy for tenant-owned tables.
create policy memberships_isolation on iam.memberships for all to sso_runtime
  using (tenant_id = iam.current_tenant_id())
  with check (tenant_id = iam.current_tenant_id());
create policy organizations_isolation on iam.organizations for all to sso_runtime
  using (tenant_id = iam.current_tenant_id())
  with check (tenant_id = iam.current_tenant_id());
create policy departments_isolation on iam.departments for all to sso_runtime
  using (tenant_id = iam.current_tenant_id())
  with check (tenant_id = iam.current_tenant_id());
create policy groups_isolation on iam.groups for all to sso_runtime
  using (tenant_id = iam.current_tenant_id())
  with check (tenant_id = iam.current_tenant_id());
create policy group_members_isolation on iam.group_members for all to sso_runtime
  using (tenant_id = iam.current_tenant_id())
  with check (tenant_id = iam.current_tenant_id());

-- Profiles are global (not tenant-owned) but only self or same-tenant visible.
create policy profiles_isolation on iam.profiles for all to sso_runtime
  using (
    id = iam.current_user_id()
    or exists (select 1 from iam.memberships m
               where m.profile_id = profiles.id
                 and m.tenant_id = iam.current_tenant_id()
                 and m.status = 'active')
  )
  with check (id = iam.current_user_id());

-- Grants: runtime role gets least-privilege DML. No TRUNCATE, no DDL.
grant usage on schema iam to sso_runtime;
grant select on iam.tenants to sso_runtime;
grant select, insert, update, delete on
  iam.profiles, iam.memberships, iam.organizations, iam.departments,
  iam.groups, iam.group_members to sso_runtime;