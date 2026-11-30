# Domain: orgs

Purpose: organizations, departments, groups, group membership (tenant-scoped).
Source: internal/orgs/{service,memory,http}.go
API: /api/v1/organizations, /departments, /groups, /groups/{id}/members.
DB: iam.organizations, departments, groups, group_members (RLS).
Auth: tenant (X-Tenant-Id).
Invariants: tenant isolation on membership; unique group name per tenant.
Tests: internal/orgs/http_test.go.
Limitations: pgx repo pending (MemoryRepo local).