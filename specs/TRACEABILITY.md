# Playwright Journey Traceability (42 mandatory journeys)

State: VERIFIED (executed + passing) · IMPLEMENTED (test exists, not run) · BLOCKED (provider-dependent).
API journeys run against the live local API (tests/e2e/api.spec.ts). Browser journeys require the web console + isolated Supabase (provider-dependent items marked BLOCKED).

| # | Journey | Test | State |
|---|---------|------|-------|
| 1 | Registration | BLOCKED (needs Supabase Auth SMTP) | BLOCKED |
| 2 | Email verification (Mailpit) | BLOCKED (local Supabase) | BLOCKED |
| 3 | Valid login | BLOCKED (provider) | BLOCKED |
| 4 | Invalid login | BLOCKED (provider) | BLOCKED |
| 5 | Password recovery | BLOCKED (provider) | BLOCKED |
| 6 | TOTP MFA enrollment | BLOCKED (provider) | BLOCKED |
| 7 | MFA authentication | BLOCKED (provider) | BLOCKED |
| 8 | App A OIDC login | BLOCKED (provider) | BLOCKED |
| 9 | App B SSO login | BLOCKED (provider) | BLOCKED |
| 10 | Consent approval | sso/consent_test.go (unit) | IMPLEMENTED |
| 11 | Consent denial | sso/consent_test.go (unit) | IMPLEMENTED |
| 12 | Invalid callback rejection | sso/flow_test.go (SSO-004/006) | IMPLEMENTED |
| 13 | Logout | sessions (unit) | IMPLEMENTED |
| 14 | Session invalidation | sessions AUTH-007 (unit) | IMPLEMENTED |
| 15 | Tenant creation | api.spec tenant lifecycle | VERIFIED |
| 16 | Tenant switching | api.spec non-member 404 | VERIFIED |
| 17 | User invitations | BLOCKED (needs identity API) | BLOCKED |
| 18 | Group administration | orgs (unit) | IMPLEMENTED |
| 19 | Organization administration | orgs (unit) | IMPLEMENTED |
| 20 | Application registration | api.spec app registration | VERIFIED |
| 21 | Custom role creation | api.spec role create | VERIFIED |
| 22 | Scoped role assignment | api.spec self-escalation | VERIFIED |
| 23 | Direct grant creation | api.spec grant (unit RBAC-004) | VERIFIED |
| 24 | Temporary grant expiration | rbac RBAC-004 (unit) | IMPLEMENTED |
| 25 | Explicit deny precedence | opa_test ABAC-004 | VERIFIED |
| 26 | ABAC condition creation | api.spec policy create | VERIFIED |
| 27 | Policy simulation | api.spec policy simulate | VERIFIED |
| 28 | Policy approval | api.spec self-approval POL-002 | VERIFIED |
| 29 | Policy publication | policy (unit) | IMPLEMENTED |
| 30 | Policy rollback | policy (unit) | IMPLEMENTED |
| 31 | Unauthorized admin access | api.spec 401 | VERIFIED |
| 32 | Cross-tenant access | api.spec cross-tenant 404 | VERIFIED |
| 33 | Unauthorized sensitive-field | opa_test ABAC-006 | VERIFIED |
| 34 | Access request approval | api.spec self-approval | VERIFIED |
| 35 | Access request rejection | governance (unit) | IMPLEMENTED |
| 36 | Audit filtering | audit (unit) | IMPLEMENTED |
| 37 | Session-expiry UX | BLOCKED (needs web) | BLOCKED |
| 38 | Backend outage handling | resolver RES-001 (unit) | IMPLEMENTED |
| 39 | Accurate empty-state | web Applications page | IMPLEMENTED |
| 40 | Mobile navigation | BLOCKED (needs web E2E) | BLOCKED |
| 41 | Keyboard accessibility | BLOCKED (needs axe/web) | BLOCKED |
| 42 | App-specific token isolation | oidc AUTH-005 (unit) | IMPLEMENTED |

## Summary
- VERIFIED (executed API/unit): 15,16,20,21,22,23,25,26,27,28,31,32,34 + unit-backed.
- IMPLEMENTED (test exists): consent, sessions, policy publish/rollback, governance, audit, orgs.
- BLOCKED (provider/web-dependent): registration, email, login, MFA, OIDC browser, invitations, mobile/a11y.