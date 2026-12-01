-- 0007_governance_access.sql
-- Access requests and approvals (tenant-scoped, RLS).
create table if not exists governance.access_requests (
  id           uuid primary key default gen_random_uuid(),
  tenant_id    uuid not null references iam.tenants(id) on delete cascade,
  requester_id text not null,
  role_id      text not null,
  reason       text not null default '',
  status       text not null default 'pending' check (status in ('pending','approved','rejected','expired')),
  approver_id  text,
  expires_at   timestamptz,
  created_at   timestamptz not null default now(),
  updated_at   timestamptz not null default now()
);
create index if not exists idx_access_requests_tenant on governance.access_requests(tenant_id);

alter table governance.access_requests enable row level security;

create policy access_requests_isolation on governance.access_requests for all to sso_runtime
  using (tenant_id = iam.current_tenant_id())
  with check (tenant_id = iam.current_tenant_id());

grant select, insert, update, delete on governance.access_requests to sso_runtime;