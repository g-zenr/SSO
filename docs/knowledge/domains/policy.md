# Domain: policy (Policy Studio)

Purpose: typed policy conditions compiled to Rego; versioning, approval,
publication, rollback, simulation.
Exclusions: no raw tenant Rego; platform guardrails live in authorization/policy.rego.
Source: internal/policy/{service,compile,evaluate,memory,http}.go
API: /api/v1/policies, /policies/{id}/versions, /versions/{vid}/approve|publish,
  /policies/{id}/rollback, /policies/simulate.
DB: policy.policies, policy_versions, policy_bindings, policy_approvals (RLS).
Auth: tenant + caller.
Invariants: separation of duties POL-002 (no self-approval); atomic publish
  POL-004; conditions validated (eq/neq/in/exists) — injection rejected.
Tests: internal/policy/service_test.go.
Limitations: pgx repo pending (MemoryRepo local); no OPA execution of tenant input.