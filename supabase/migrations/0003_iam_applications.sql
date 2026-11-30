-- 0003_iam_applications.sql
-- Registered applications, scopes, service principals.
-- Reconciliation with real provider OAuth clients is operator-assisted and
-- tracked via provider_client_id (APP-01). Creating a row does NOT provision a
-- provider OAuth client.

create table if not exists iam.applications (
  id                   uuid primary key default gen_random_uuid(),
  tenant_id            uuid not null references iam.tenants(id) on delete cascade,
  slug                 text not null,
  name                 text not null,
  description          text,
  -- Provider linkage (nullable until reconciled with a real OAuth client).
  provider_client_id   text,
  client_type          text not null default 'web' check (client_type in ('web','spa','native','service')),
  redirect_uris        text[] not null default '{}',
  scopes               text[] not null default '{}',
  status               text not null default 'active' check (status in ('active','suspended')),
  created_at           timestamptz not null default now(),
  updated_at           timestamptz not null default now(),
  unique (tenant_id, slug)
);
create index if not exists idx_applications_tenant on iam.applications(tenant_id);

create table if not exists iam.application_scopes (
  id             uuid primary key default gen_random_uuid(),
  application_id uuid not null references iam.applications(id) on delete cascade,
  name           text not null,
  description    text,
  unique (application_id, name)
);

-- Service principals: machine identities with hashed opaque credentials.
-- secret_hash is a one-way hash; plaintext is shown once at creation (APP-01).
create table if not exists iam.service_principals (
  id             uuid primary key default gen_random_uuid(),
  tenant_id      uuid not null references iam.tenants(id) on delete cascade,
  application_id uuid references iam.applications(id) on delete set null,
  name           text not null,
  secret_hash    text not null,
  secret_prefix  text not null,
  expires_at     timestamptz,
  revoked_at     timestamptz,
  created_at     timestamptz not null default now(),
  unique (tenant_id, name)
);
create index if not exists idx_service_principals_tenant on iam.service_principals(tenant_id);

alter table iam.applications       enable row level security;
alter table iam.application_scopes enable row level security;
alter table iam.service_principals enable row level security;

create policy applications_isolation on iam.applications for all to sso_runtime
  using (tenant_id = iam.current_tenant_id())
  with check (tenant_id = iam.current_tenant_id());
create policy application_scopes_isolation on iam.application_scopes for all to sso_runtime
  using (exists (select 1 from iam.applications a
                 where a.id = application_scopes.application_id
                   and a.tenant_id = iam.current_tenant_id()))
  with check (exists (select 1 from iam.applications a
                 where a.id = application_scopes.application_id
                   and a.tenant_id = iam.current_tenant_id()));
create policy service_principals_isolation on iam.service_principals for all to sso_runtime
  using (tenant_id = iam.current_tenant_id())
  with check (tenant_id = iam.current_tenant_id());

do $$
begin
  execute 'drop trigger if exists trg_touch_applications on iam.applications';
  execute 'create trigger trg_touch_applications before update on iam.applications
    for each row execute function iam.touch_updated_at()';
end $$;

grant usage on schema iam to sso_runtime;
grant select, insert, update, delete on
  iam.applications, iam.application_scopes, iam.service_principals to sso_runtime;