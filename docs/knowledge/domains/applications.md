# Domain: applications

Purpose: application registry, scopes, redirect allowlists, service identities.
Exclusions: does not provision provider OAuth clients (operator-assisted).
Source: internal/applications/{service,pg,memory,secret,http}.go
API: POST/GET/PATCH /api/v1/applications, suspend, service-principals.
DB: iam.applications, application_scopes, service_principals (RLS).
Auth: tenant context (X-Tenant-Id) required; RLS enforces isolation.
Invariants: redirect URIs exact (no wildcard/insecure) SSO-002; SP secrets hashed.
Tests: internal/applications/http_test.go. Command: scripts/tasks.sh test.
Limitations: PGRepo requires DATABASE_URL (blocked); MemoryRepo used locally.