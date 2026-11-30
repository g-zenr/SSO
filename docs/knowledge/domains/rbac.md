# Domain: rbac

Purpose: roles, permission catalog, scoped assignments, direct grants.
Exclusions: ABAC evaluation lives in authorization; this is RBAC data.
Source: internal/rbac/{service,memory,http}.go
API: /api/v1/permissions, /roles, /roles/{id}/assign, /grants.
DB: authz.permissions, roles, role_permissions, role_assignments, grants (RLS).
Auth: tenant + caller (X-Tenant-Id, X-Profile-Id).
Invariants: no self-escalation (RBAC-002); guardrail perms not grantable;
  scopes SELF..PLATFORM; expiry filtered (RBAC-004).
Tests: internal/rbac/service_test.go.
Limitations: pgx repo pending (MemoryRepo local).