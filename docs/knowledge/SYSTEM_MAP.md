# System Map

```
Browser (React IAM console)
   │  OIDC auth-code + PKCE
   ▼
Go API (Chi)  cmd/api
   ├── platform/   config, http, middleware, health, errors, logging
   ├── identity/   profiles, lifecycle (Supabase Auth authority)
   ├── authentication/ OIDC/SSO orchestration (provider-backed)
   ├── authorization/ RBAC + ABAC(OPA) + ReBAC decision engine
   ├── tenants/    tenants, memberships, orgs, groups
   ├── applications/ registry, scopes, service principals
   ├── policies/   policy drafts→publish, simulator
   ├── sessions/   session visibility, revocation, MFA step-up
   ├── governance/ access requests, approvals, reviews
   ├── audit/      append-only audit + outbox
   └── integrations/ webhooks (SSRF-safe)
        │ pgx (restricted runtime role, RLS)
        ▼
Supabase Postgres (private schemas: iam/authz/policy/governance/audit/integration)
Supabase Auth (credentials, OAuth/OIDC provider, MFA)
```

## Trust boundaries
- Browser is untrusted. All authorization enforced server-side.
- Runtime DB role is restricted; RLS is defense-in-depth, not the only control.
- OPA policies: platform guardrails immutable; tenant policies typed & compiled.
- Webhooks: SSRF-protected egress only.