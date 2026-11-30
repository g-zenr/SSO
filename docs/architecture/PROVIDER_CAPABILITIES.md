# Provider Capabilities — Supabase

Verified via Supabase MCP (metadata-only) on 2026-12-01.

## Project
- ref: zfxkqxobxpvxpsxsynka  (name "SSO", region ap-northeast-1)
- status: ACTIVE_HEALTHY, Postgres 17.12.0.002 (engine 17, GA)
- created: 2026-11-30 — fresh, dedicated, no application data (all auth.* row counts 0 except schema_migrations=85)
- public schema: empty
- migrations list: empty
- security/performance/health advisors: complete, 0 issues

## Auth / OAuth capabilities (from auth schema inspection)
- `auth.oauth_clients`, `auth.oauth_authorizations`, `auth.oauth_consents`,
  `auth.oauth_client_states`, `auth.custom_oauth_providers` present
  → Supabase OAuth 2.1 / OIDC **provider** available (authorization-code + refresh).
- MFA tables present: `auth.mfa_factors`, `auth.mfa_challenges`, `auth.mfa_amr_claims`.
- Identities: `auth.identities` (issuer+subject mapping available).
- Sessions/refresh tokens: `auth.sessions`, `auth.refresh_tokens`.
- SAML/SSO: `auth.sso_providers`, `auth.saml_providers` present.
- WebAuthn: `auth.webauthn_credentials` present.

## Verified vs assumed
- VERIFIED (metadata): project identity, emptiness, OAuth provider tables exist, advisors clean.
- NOT YET VERIFIED: live OIDC discovery/JWKS endpoints, PKCE enforcement, hosted email (SMTP),
  direct DB connectivity (blocked pending credential rotation).

## Blockers
- Direct DB (DATABASE_URL / MIGRATION_DATABASE_URL): BLOCKED — prior password exposed, rotation
  not confirmed. Use MCP apply_migration for hosted DDL (independent of DB password).
- Supabase CLI: not installed locally.
- Go toolchain: installing.