# Domain: audit + governance

Purpose: append-only audit events + access request approvals.
Exclusions: audit integrity vs DBA is documented, not absolute.
Source: internal/audit/*, internal/governance/*
API: GET /api/v1/audit/events; /access-requests (create/list/approve/reject).
DB: audit.security_events, decision_events (INSERT+SELECT only, RLS);
  governance.access_requests, approvals (RLS).
Auth: tenant + caller.
Invariants: AUD-001 runtime cannot delete audit; separation of duties
  (no self-approval); no secrets in events.
Tests: internal/audit/service_test.go, internal/governance/service_test.go.
Limitations: pgx repos pending (MemoryRepo local).