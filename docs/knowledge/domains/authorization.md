# Domain: authorization

Purpose: authorization decision engine (RBAC + ABAC via embedded OPA + ReBAC).
Exclusions: RBAC data lives in rbac; policy authoring in policy. This package decides.
Source: internal/authorization/{engine,opa,policy.rego,resolver,http,batch,decode}.go
API: POST /api/v1/authorize, POST /api/v1/authorize/batch.
DB: none directly (consumes rbac/policy via PrincipalResolver).
Auth: bearer; tenant context required.
Invariants: default-deny (#1), explicit-deny precedence (#2/# ABAC-004), spoofed-attr
  defense (#ABAC-003), missing-tenant deny (#TEN-006), resolution-failure fail-closed (#RES-001).
Tests: internal/authorization/{opa_test,resolver_test,http_test,batch_test,bench_test}.go.
Command: scripts/tasks.sh test-policy.