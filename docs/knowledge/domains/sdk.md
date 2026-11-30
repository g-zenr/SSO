# Domain: sdk/go

Purpose: official Go SDK for the authorization API.
Source: sdk/go/sso.go
Capabilities: typed Authorize client, bounded timeout, fail-closed (errors deny).
Browser vs backend: backend-only; never embed service credentials in browsers.
Tests: sdk/go/sso_test.go (allow, transport-deny, http-deny).
Limitations: Python/TypeScript SDKs NOT implemented.