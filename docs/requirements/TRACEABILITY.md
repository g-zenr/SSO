# Requirements Traceability

Requirement IDs map to tests. Filled as features land.

| Req ID | Requirement | Domain | Tests | State |
|--------|-------------|--------|-------|-------|
| AUTH-001 | Valid authentication succeeds | identity | | NOT_STARTED |
| AUTH-002 | Invalid credentials denied | identity | | NOT_STARTED |
| AUTH-003 | Expired tokens denied | oidc | internal/authentication/oidc/validate_test.go | VERIFIED |
| AUTH-004 | Incorrect issuer denied | oidc | internal/authentication/oidc/validate_test.go | VERIFIED |
| AUTH-005 | Incorrect application binding denied | oidc | internal/authentication/oidc/validate_test.go | VERIFIED |
| AUTH-006 | ID token misuse denied | oidc | internal/authentication/oidc/validate_test.go | VERIFIED |
| AUTH-007 | Revoked sessions denied within window | sessions | | NOT_STARTED |
| AUTH-008 | Missing privileged MFA denied | authz | internal/authorization/opa_test.go | VERIFIED |
| SSO-001 | Two apps share identity securely | oidc | | NOT_STARTED |
| SSO-002 | Invalid redirect URIs rejected | oidc | | NOT_STARTED |
| TEN-001 | Cross-tenant reads denied | tenants | supabase/tests/local/01_rls_privileges.test.sql | VERIFIED |
| TEN-002 | Cross-tenant writes denied | tenants | supabase/tests/local/01_rls_privileges.test.sql | VERIFIED |
| TEN-006 | Missing tenant context denied | tenants | supabase/tests/local/01_rls_privileges.test.sql | VERIFIED |
| RBAC-002 | Self-escalation denied | rbac | | NOT_STARTED |
| ABAC-004 | Explicit deny overrides allow | abac | internal/authorization/opa_test.go | VERIFIED |
| ABAC-006 | Unauthorized fields masked | abac | internal/authorization/opa_test.go | VERIFIED |
| AUD-001 | Runtime audit deletion denied | audit | supabase/tests/local/01_rls_privileges.test.sql | VERIFIED |
| AUD-002 | Secrets never enter logs | audit | internal/platform/logging/logging_test.go | VERIFIED |
| DB-001 | Runtime role cannot modify schema | db | supabase/tests/local/01_rls_privileges.test.sql | VERIFIED |
| DB-002 | Runtime role cannot bypass RLS | db | supabase/tests/local/01_rls_privileges.test.sql | VERIFIED |
| ENV-001 | Missing secrets → safe startup failure | platform | internal/platform/config/config_test.go | VERIFIED |
| SEC-002 | Browser bundle has no privileged keys | security | | NOT_STARTED |

(Full set in master directive §27; expanded as implemented.)