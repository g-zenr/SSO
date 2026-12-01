# Journey Traceability (42 mandatory journeys)

Classifications: UNIT · API-INTEGRATION · DATABASE-INTEGRATION · BROWSER-E2E · A11Y · HOSTED-SMOKE.
State: VERIFIED (executed+passing) · IMPLEMENTED (test exists) · BLOCKED (provider/local Supabase).

API journeys run against the live local API (tests/e2e/api.spec.ts, 14 VERIFIED).
Browser journeys require local Supabase + web server (BLOCKED pending P2).

| # | Journey | Class | Test | State |
|---|---------|-------|------|-------|
| 1 | Registration | BROWSER | BLOCKED (local Supabase) | BLOCKED |
| 2 | Email verification | BROWSER | BLOCKED (Mailpit) | BLOCKED |
| 3 | Valid login | BROWSER | BLOCKED (provider) | BLOCKED |
| 4 | Invalid login | BROWSER | BLOCKED | BLOCKED |
| 5 | Password recovery | BROWSER | BLOCKED | BLOCKED |
| 6 | TOTP MFA enrollment | BROWSER | BLOCKED | BLOCKED |
| 7 | MFA authentication | BROWSER | BLOCKED | BLOCKED |
| 8 | App A OIDC login | BROWSER | BLOCKED | BLOCKED |
| 9 | App B SSO login | BROWSER | BLOCKED | BLOCKED |
| 10 | Consent approval | UNIT | sso/consent_test.go | IMPLEMENTED |
| 11 | Consent denial | UNIT | sso/consent_test.go | IMPLEMENTED |
| 12 | Invalid callback | UNIT | sso/flow_test.go | IMPLEMENTED |
| 13 | Logout | UNIT | sessions | IMPLEMENTED |
| 14 | Session invalidation | UNIT | sessions AUTH-007 | IMPLEMENTED |
| 15 | Tenant creation | API | api.spec | VERIFIED |
| 16 | Tenant switching | API | api.spec non-member 404 | VERIFIED |
| 17 | User invitations | BROWSER | BLOCKED (identity API) | BLOCKED |
| 18 | Group administration | DATABASE | integration orgs | VERIFIED |
| 19 | Organization administration | DATABASE | integration orgs | VERIFIED |
| 20 | Application registration | API | api.spec | VERIFIED |
| 21 | Custom role creation | API | api.spec | VERIFIED |
| 22 | Scoped role assignment | API | api.spec self-escalation | VERIFIED |
| 23 | Direct grant creation | API+DB | api.spec + rbac | VERIFIED |
| 24 | Temporary grant expiration | UNIT | rbac RBAC-004 | IMPLEMENTED |
| 25 | Explicit deny precedence | UNIT | opa_test ABAC-004 | VERIFIED |
| 26 | ABAC condition creation | API | api.spec policy | VERIFIED |
| 27 | Policy simulation | API | api.spec | VERIFIED |
| 28 | Policy approval | API | api.spec POL-002 | VERIFIED |
| 29 | Policy publication | DATABASE | integration policy | VERIFIED |
| 30 | Policy rollback | UNIT | policy | IMPLEMENTED |
| 31 | Unauthorized admin | API | api.spec 401 | VERIFIED |
| 32 | Cross-tenant access | API+DB | api.spec + integration | VERIFIED |
| 33 | Sensitive-field | UNIT | opa_test ABAC-006 | VERIFIED |
| 34 | Access request approval | API | api.spec | VERIFIED |
| 35 | Access request rejection | UNIT | governance | IMPLEMENTED |
| 36 | Audit filtering | DATABASE | integration audit | VERIFIED |
| 37 | Session-expiry UX | BROWSER | BLOCKED (web) | BLOCKED |
| 38 | Backend outage | UNIT | resolver RES-001 | IMPLEMENTED |
| 39 | Empty-state | BROWSER | web page | IMPLEMENTED |
| 40 | Mobile navigation | A11Y/BROWSER | BLOCKED | BLOCKED |
| 41 | Keyboard a11y | A11Y | BLOCKED (axe) | BLOCKED |
| 42 | App token isolation | UNIT | oidc AUTH-005 | IMPLEMENTED |

## Summary
- VERIFIED: 15,16,18,19,20,21,22,23,25,26,27,28,29,31,32,33,34,36 (API/DB/unit executed).
- IMPLEMENTED: consent, sessions, policy rollback, governance, audit, empty-state, outage, token isolation.
- BLOCKED: registration/email/login/MFA/OIDC browser/invitations/mobile/a11y (local Supabase + provider).