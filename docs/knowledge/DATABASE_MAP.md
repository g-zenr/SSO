# Database Map

Generated from applied migrations + hosted metadata (2026-12-01). All tables RLS-enabled.
Runtime role: `sso_runtime` (non-superuser, no BYPASSRLS, no DDL).

## iam
- tenants [RLS] — tenant root
- profiles [RLS] — 1:1 with auth.users
- memberships [RLS] — profile↔tenant
- organizations [RLS], departments [RLS]
- groups [RLS], group_members [RLS]
- applications [RLS], application_scopes [RLS], service_principals [RLS]

## authz
- permissions [RLS] — catalog (guardrail flag)
- roles [RLS] — system (tenant_id NULL) + custom
- role_permissions [RLS], role_assignments [RLS] (scoped), grants [RLS] (expiry)

## policy
- policies [RLS], policy_versions [RLS] (immutable, one published),
  policy_bindings [RLS], policy_approvals [RLS]

## audit (append-only for runtime: INSERT+SELECT only)
- security_events [RLS], decision_events [RLS]

## Provider-owned (do not manipulate directly)
- auth.* (Supabase Auth), storage.*

## Migrations
0001 schemas/roles/context · 0002 identity/tenancy · 0003 applications ·
0004 rbac · 0005 policy/audit. Applied to hosted via Supabase MCP.