# Domain: authentication

Purpose: OIDC token validation (purpose-specific) + SSO auth-code/PKCE flow + consent.
Exclusions: not a homemade OAuth server; drives Supabase Auth provider.
Source: internal/authentication/oidc/validate.go, internal/authentication/sso/{flow,consent}.go
Invariants: ID-token misuse denied (#AUTH-006), client binding (#AUTH-005), state/nonce/PKCE
  (#SSO-002/004/006), consent denial blocks (#SSO-005).
Tests: internal/authentication/oidc/validate_test.go, sso/{flow,consent}_test.go.