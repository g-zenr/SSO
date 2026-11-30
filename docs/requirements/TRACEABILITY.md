# Requirements Traceability

Requirement IDs map to tests. Filled as features land.

| Req ID | Requirement | Domain | Tests | State |
|--------|-------------|--------|-------|-------|
| AUTH-001 | Valid authentication succeeds | identity | | NOT_STARTED |
| AUTH-002 | Invalid credentials denied | identity | | NOT_STARTED |
| AUTH-007 | Revoked sessions denied within window | sessions | | NOT_STARTED |
| SSO-001 | Two apps share identity securely | oidc | | NOT_STARTED |
| SSO-002 | Invalid redirect URIs rejected | oidc | | NOT_STARTED |
| TEN-001 | Cross-tenant reads denied | tenants | | NOT_STARTED |
| TEN-006 | Missing tenant context denied | tenants | | NOT_STARTED |
| RBAC-002 | Self-escalation denied | rbac | | NOT_STARTED |
| ABAC-004 | Explicit deny overrides allow | abac | | NOT_STARTED |
| AUD-001 | Runtime audit deletion denied | audit | | NOT_STARTED |
| AUD-002 | Secrets never enter logs | audit | | NOT_STARTED |
| DB-001 | Runtime role cannot modify schema | db | | NOT_STARTED |
| DB-002 | Runtime role cannot bypass RLS | db | | NOT_STARTED |
| ENV-001 | Missing secrets → safe startup failure | platform | | NOT_STARTED |
| SEC-002 | Browser bundle has no privileged keys | security | | NOT_STARTED |

(Full set in master directive §27; expanded as implemented.)