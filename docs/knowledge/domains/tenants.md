# Domain: tenants

Purpose: tenant lifecycle + membership-gated access.
Source: internal/tenants/{service,memory,http}.go
API: POST /api/v1/tenants, GET /api/v1/tenants/{id}.
DB: iam.tenants, memberships (RLS; tenant context per tx).
Auth: tenant (X-Tenant-Id) + caller (X-Profile-Id) for reads.
Invariants: non-members get 404 (no existence leak); missing context denies.
Tests: internal/tenants/service_test.go, http_test.go.
Limitations: pgx repo pending (MemoryRepo local).