-- 0006_iam_sessions.sql
-- Session visibility and revocation metadata (tenant-scoped, RLS).
create table if not exists iam.sessions (
  id          uuid primary key default gen_random_uuid(),
  tenant_id   uuid not null references iam.tenants(id) on delete cascade,
  subject_id  text not null,
  application text not null default '',
  created_at  timestamptz not null default now(),
  expires_at  timestamptz not null,
  revoked_at  timestamptz
);
create index if not exists idx_sessions_tenant on iam.sessions(tenant_id);
create index if not exists idx_sessions_subject on iam.sessions(subject_id);

alter table iam.sessions enable row level security;

create policy sessions_isolation on iam.sessions for all to sso_runtime
  using (tenant_id = iam.current_tenant_id())
  with check (tenant_id = iam.current_tenant_id());

grant select, insert, update, delete on iam.sessions to sso_runtime;