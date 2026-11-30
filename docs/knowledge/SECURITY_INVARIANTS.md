# Security Invariants (MUST hold)

1. Default deny. Errors, missing attributes, unknown actions, ambiguous results → DENY.
2. Explicit deny overrides allow.
3. Tenant context never trusted without server-side membership + ownership check.
4. No cross-tenant reads/writes/lists/exports.
5. Runtime DB role: non-superuser, no BYPASSRLS, no schema DDL, no role mgmt.
6. Missing tenant context → tenant-owned access denied (RLS + app).
7. No secrets/tokens/passwords/TOTP/connection strings in logs, errors, reports, commits.
8. ID tokens rejected as business API credentials; audience alone insufficient — client binding required.
9. Redirect URIs exact-match allowlist; state + nonce + PKCE S256 enforced.
10. No self-escalation; no last-admin lockout; no cross-tenant role assignment.
11. Tenant-authored policies cannot weaken platform guardrails; no raw tenant Rego.
12. Audit is append-only for runtime role; integrity boundary documented honestly.
13. Webhook egress SSRF-protected; bounded retries; idempotent.
14. Missing mandatory secrets → startup fails safe (no fallback secrets).
15. TLS verification never silently downgraded.
16. Browser bundle contains no privileged/secret keys.
17. Service identities cannot impersonate humans without trusted delegation.
18. Revocation enforced within documented window; no indefinite stale-cache bypass.