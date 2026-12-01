-- 0008_fix_group_members_rls.sql
-- Tighten group_members RLS so a member row cannot reference a group in another
-- tenant. The original policy only checked tenant_id = current_tenant_id();
-- add an EXISTS check that the group belongs to the current tenant.
drop policy if exists group_members_isolation on iam.group_members;

create policy group_members_isolation on iam.group_members for all to sso_runtime
  using (
    tenant_id = iam.current_tenant_id()
    and exists (select 1 from iam.groups g where g.id = group_members.group_id and g.tenant_id = iam.current_tenant_id())
  )
  with check (
    tenant_id = iam.current_tenant_id()
    and exists (select 1 from iam.groups g where g.id = group_members.group_id and g.tenant_id = iam.current_tenant_id())
  );