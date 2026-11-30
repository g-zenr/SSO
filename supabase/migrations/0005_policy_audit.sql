-- 0005_policy_audit.sql
-- Policy drafts/versions/bindings/approvals/publications and append-only audit.

-- Policies: a logical policy with typed conditions compiled to Rego templates.
create table if not exists policy.policies (
  id          uuid primary key default gen_random_uuid(),
  tenant_id   uuid not null references iam.tenants(id) on delete cascade,
  key         text not null,
  name        text not null,
  description text,
  status      text not null default 'draft' check (status in ('draft','published','archived')),
  created_by  uuid references iam.profiles(id) on delete set null,
  created_at  timestamptz not null default now(),
  updated_at  timestamptz not null default now(),
  unique (tenant_id, key)
);
create index if not exists idx_policies_tenant on policy.policies(tenant_id);

-- Immutable published versions. conditions is typed JSON compiled to Rego.
create table if not exists policy.policy_versions (
  id          uuid primary key default gen_random_uuid(),
  policy_id   uuid not null references policy.policies(id) on delete cascade,
  version     int  not null,
  conditions  jsonb not null,
  rego_source text not null,
  status      text not null default 'draft' check (status in ('draft','approved','published','rolled_back')),
  approved_by uuid references iam.profiles(id) on delete set null,
  published_at timestamptz,
  created_at  timestamptz not null default now(),
  unique (policy_id, version)
);
create index if not exists idx_policy_versions_policy on policy.policy_versions(policy_id);

-- Exactly one published version per policy enforced by partial unique index.
create unique index if not exists uq_one_published_version
  on policy.policy_versions(policy_id) where status = 'published';

create table if not exists policy.policy_bindings (
  id          uuid primary key default gen_random_uuid(),
  policy_id   uuid not null references policy.policies(id) on delete cascade,
  application_id uuid references iam.applications(id) on delete cascade,
  resource    text not null,
  action      text not null,
  created_at  timestamptz not null default now()
);

create table if not exists policy.policy_approvals (
  id          uuid primary key default gen_random_uuid(),
  policy_version_id uuid not null references policy.policy_versions(id) on delete cascade,
  approver_id uuid not null references iam.profiles(id) on delete cascade,
  decision    text not null check (decision in ('approved','rejected')),
  created_at  timestamptz not null default now()
);

-- Append-only audit (AUD-001). Runtime role may INSERT and SELECT, never UPDATE/DELETE.
create table if not exists audit.security_events (
  id            uuid primary key default gen_random_uuid(),
  tenant_id     uuid references iam.tenants(id) on delete set null,
  application_id uuid,
  actor_id      uuid,
  action        text not null,
  resource      text,
  decision      text,
  correlation_id text,
  policy_version_id uuid,
  metadata      jsonb not null default '{}',
  created_at    timestamptz not null default now()
);
create index if not exists idx_security_events_tenant on audit.security_events(tenant_id);
create index if not exists idx_security_events_created on audit.security_events(created_at);

create table if not exists audit.decision_events (
  id            uuid primary key default gen_random_uuid(),
  tenant_id     uuid references iam.tenants(id) on delete set null,
  application_id uuid,
  actor_id      uuid,
  resource      text,
  action        text not null,
  decision      text not null,
  reason_codes  text[] not null default '{}',
  obligations   jsonb not null default '{}',
  policy_version_id uuid,
  correlation_id text,
  created_at    timestamptz not null default now()
);
create index if not exists idx_decision_events_tenant on audit.decision_events(tenant_id);

-- RLS
alter table policy.policies          enable row level security;
alter table policy.policy_versions   enable row level security;
alter table policy.policy_bindings   enable row level security;
alter table policy.policy_approvals  enable row level security;
alter table audit.security_events    enable row level security;
alter table audit.decision_events    enable row level security;

create policy policies_isolation on policy.policies for all to sso_runtime
  using (tenant_id = iam.current_tenant_id()) with check (tenant_id = iam.current_tenant_id());
create policy policy_versions_isolation on policy.policy_versions for all to sso_runtime
  using (exists (select 1 from policy.policies p where p.id = policy_versions.policy_id and p.tenant_id = iam.current_tenant_id()))
  with check (exists (select 1 from policy.policies p where p.id = policy_versions.policy_id and p.tenant_id = iam.current_tenant_id()));
create policy policy_bindings_isolation on policy.policy_bindings for all to sso_runtime
  using (exists (select 1 from policy.policies p where p.id = policy_bindings.policy_id and p.tenant_id = iam.current_tenant_id()))
  with check (exists (select 1 from policy.policies p where p.id = policy_bindings.policy_id and p.tenant_id = iam.current_tenant_id()));
create policy policy_approvals_isolation on policy.policy_approvals for all to sso_runtime
  using (exists (select 1 from policy.policy_versions pv join policy.policies p on p.id = pv.policy_id
                 where pv.id = policy_approvals.policy_version_id and p.tenant_id = iam.current_tenant_id()))
  with check (exists (select 1 from policy.policy_versions pv join policy.policies p on p.id = pv.policy_id
                 where pv.id = policy_approvals.policy_version_id and p.tenant_id = iam.current_tenant_id()));

-- Audit: tenant-scoped read + append-only insert. No update/delete grant.
create policy security_events_isolation on audit.security_events for select to sso_runtime
  using (tenant_id = iam.current_tenant_id());
create policy security_events_insert on audit.security_events for insert to sso_runtime
  with check (tenant_id = iam.current_tenant_id());
create policy decision_events_isolation on audit.decision_events for select to sso_runtime
  using (tenant_id = iam.current_tenant_id());
create policy decision_events_insert on audit.decision_events for insert to sso_runtime
  with check (tenant_id = iam.current_tenant_id());

do $do$ begin
  execute 'drop trigger if exists trg_touch_policies on policy.policies';
  execute 'create trigger trg_touch_policies before update on policy.policies for each row execute function iam.touch_updated_at()';
end $do$;

grant usage on schema policy, audit to sso_runtime;
grant select, insert, update, delete on
  policy.policies, policy.policy_versions, policy.policy_bindings, policy.policy_approvals to sso_runtime;
-- Append-only: insert+select only for audit.
grant select, insert on audit.security_events, audit.decision_events to sso_runtime;