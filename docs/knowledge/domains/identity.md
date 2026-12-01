# Domain: identity

Purpose: account lifecycle via Supabase Auth (credential authority); profile mapping.
Exclusions: no password storage; no email as stable key.
Source: internal/identity/{service,supabase}.go
DB: iam.profiles (1:1 auth.users).
Invariants: immutable issuer+subject (#ID-01), generic errors (no enumeration).
Tests: internal/identity/{service_test,supabase_test}.go.