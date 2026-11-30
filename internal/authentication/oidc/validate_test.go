package oidc

import (
	"context"
	"errors"
	"testing"
	"time"
)

var now = time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)

func idTokenClaims() Claims {
	return Claims{
		Issuer:   "https://issuer.example",
		Subject:  "user-1",
		Audience: []string{"client-a"},
		Expiry:   now.Add(time.Hour),
		IssuedAt: now,
		Nonce:    "nonce-123",
		ClientID: "client-a",
		TokenUse: "id_token",
	}
}

func TestIDTokenValid(t *testing.T) {
	c := idTokenClaims()
	exp := TokenValidation{Issuer: "https://issuer.example", ClientID: "client-a", Nonce: "nonce-123", AllowedAlgs: []string{"RS256"}}
	if err := ValidateClaims(c, PurposeIDToken, exp, now); err != nil {
		t.Fatalf("expected valid, got %v", err)
	}
}

func TestExpiredTokenDenied(t *testing.T) {
	c := idTokenClaims()
	c.Expiry = now.Add(-time.Minute)
	exp := TokenValidation{Issuer: "https://issuer.example", ClientID: "client-a", Nonce: "nonce-123"}
	if err := ValidateClaims(c, PurposeIDToken, exp, now); !errors.Is(err, ErrInvalidToken) {
		t.Fatal("AUTH-003: expired token must be denied")
	}
}

func TestIncorrectIssuerDenied(t *testing.T) {
	c := idTokenClaims()
	exp := TokenValidation{Issuer: "https://evil.example", ClientID: "client-a", Nonce: "nonce-123"}
	if err := ValidateClaims(c, PurposeIDToken, exp, now); !errors.Is(err, ErrInvalidToken) {
		t.Fatal("AUTH-004: incorrect issuer must be denied")
	}
}

func TestIncorrectClientBindingDenied(t *testing.T) {
	c := idTokenClaims()
	exp := TokenValidation{Issuer: "https://issuer.example", ClientID: "client-b", Nonce: "nonce-123"}
	if err := ValidateClaims(c, PurposeIDToken, exp, now); !errors.Is(err, ErrInvalidToken) {
		t.Fatal("AUTH-005: incorrect client binding must be denied")
	}
}

func TestInvalidNonceDenied(t *testing.T) {
	c := idTokenClaims()
	exp := TokenValidation{Issuer: "https://issuer.example", ClientID: "client-a", Nonce: "different"}
	if err := ValidateClaims(c, PurposeIDToken, exp, now); !errors.Is(err, ErrInvalidToken) {
		t.Fatal("SSO-006: invalid nonce must be denied")
	}
}

func TestIDTokenMisuseDenied(t *testing.T) {
	c := idTokenClaims() // TokenUse id_token
	err := RejectIDTokenAsAccess(c)
	if !errors.Is(err, ErrInvalidToken) {
		t.Fatal("AUTH-006: ID token misuse must be denied")
	}
	// Also via service purpose validation.
	exp := TokenValidation{Issuer: "https://issuer.example", ClientID: "client-a"}
	if err := ValidateClaims(c, PurposeService, exp, now); !errors.Is(err, ErrInvalidToken) {
		t.Fatal("AUTH-006: ID token as service credential must be denied")
	}
}

func TestAccessTokenRequiresMFAAndFreshness(t *testing.T) {
	c := Claims{
		Issuer: "https://issuer.example", Subject: "u", Audience: []string{"api"},
		Expiry: now.Add(time.Hour), IssuedAt: now, ClientID: "client-a", TokenUse: "access_token",
		AMR: []string{"pwd"},
	}
	exp := TokenValidation{Issuer: "https://issuer.example", ClientID: "client-a", RequireMFA: true}
	if err := ValidateClaims(c, PurposeAccessToken, exp, now); !errors.Is(err, ErrInvalidToken) {
		t.Fatal("AUTH-008: access token without MFA must be denied")
	}
	c.AMR = []string{"pwd", "mfa"}
	if err := ValidateClaims(c, PurposeAccessToken, exp, now); err != nil {
		t.Fatalf("expected valid with MFA, got %v", err)
	}
}

func TestAccessTokenMaxAge(t *testing.T) {
	c := Claims{
		Issuer: "https://issuer.example", Expiry: now.Add(time.Hour),
		IssuedAt: now.Add(-2 * time.Hour), ClientID: "client-a", TokenUse: "access_token",
	}
	exp := TokenValidation{Issuer: "https://issuer.example", ClientID: "client-a", MaxAge: time.Hour}
	if err := ValidateClaims(c, PurposeAccessToken, exp, now); !errors.Is(err, ErrInvalidToken) {
		t.Fatal("stale access token must be denied")
	}
}

// compile-time check that Validator interface is satisfiable.
var _ Validator = (Validator)(nil)
var _ = context.Background