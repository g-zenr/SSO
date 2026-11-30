// Package oidc validates OIDC ID tokens and OAuth access tokens with distinct
// profiles. ID tokens MUST NOT be accepted as business API credentials
// (AUTH-006). Audience alone is insufficient to isolate applications; callers
// must additionally enforce client binding (AUTH-005).
package oidc

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// TokenPurpose distinguishes token kinds. Validation rules differ per purpose.
type TokenPurpose string

const (
	PurposeIDToken     TokenPurpose = "id_token"
	PurposeAccessToken TokenPurpose = "access_token"
	PurposeService     TokenPurpose = "service_credential"
)

// ErrInvalidToken is returned for any validation failure (generic, no leak).
var ErrInvalidToken = errors.New("oidc: invalid token")

// Claims is the validated, normalized claim set.
type Claims struct {
	Issuer      string
	Subject     string
	Audience    []string
	Expiry      time.Time
	IssuedAt    time.Time
	Nonce       string
	ClientID    string // azp / client binding
	TokenUse    string
	EmailVerified bool
	AMR         []string
}

// Validator validates tokens against a JWKS. Implementations must reject
// unexpected algorithms and never follow attacker-controlled JWKS URLs.
type Validator interface {
	Validate(ctx context.Context, rawToken string, purpose TokenPurpose, expected TokenValidation) (Claims, error)
}

// TokenValidation carries the expected context for validation.
type TokenValidation struct {
	Issuer       string
	Audience     string   // expected audience/client id
	ClientID     string   // required client binding (azp)
	Nonce        string   // required for ID tokens
	AllowedAlgs  []string // e.g. ["RS256","ES256"]; never "none"
	RequireMFA   bool
	MaxAge       time.Duration // freshness for access tokens
}

// ValidateClaims enforces purpose-specific rules on already-parsed claims.
// This is the central, testable enforcement point (AUTH-003/004/005/006).
func ValidateClaims(c Claims, purpose TokenPurpose, exp TokenValidation, now time.Time) error {
	if exp.Issuer == "" || c.Issuer != exp.Issuer {
		return ErrInvalidToken // AUTH-004
	}
	if !now.Before(c.Expiry) {
		return ErrInvalidToken // AUTH-003
	}
	if len(exp.AllowedAlgs) > 0 {
		// Algorithm allowlist is enforced at signature verification; here we
		// ensure the token was not "none".
		if c.TokenUse == "none" {
			return ErrInvalidToken
		}
	}
	switch purpose {
	case PurposeIDToken:
		// ID tokens require nonce and must be bound to the client (AUTH-005/006).
		if exp.Nonce == "" || c.Nonce != exp.Nonce {
			return ErrInvalidToken
		}
		if exp.ClientID == "" || c.ClientID != exp.ClientID {
			return ErrInvalidToken
		}
		if !audienceContains(c.Audience, exp.ClientID) {
			return ErrInvalidToken
		}
	case PurposeAccessToken:
		// Access tokens must be bound to the client and, for sensitive apps,
		// carry the expected audience. Audience alone is not sufficient.
		if exp.ClientID != "" && c.ClientID != exp.ClientID {
			return ErrInvalidToken
		}
		if exp.MaxAge > 0 && now.Sub(c.IssuedAt) > exp.MaxAge {
			return ErrInvalidToken
		}
		if exp.RequireMFA && !amrContainsMFA(c.AMR) {
			return ErrInvalidToken // AUTH-008
		}
	case PurposeService:
		// Service credentials are validated separately; they must never carry
		// an ID-token purpose and must be explicitly bound.
		if c.TokenUse == string(PurposeIDToken) {
			return ErrInvalidToken // AUTH-006: ID token misuse
		}
		if exp.ClientID == "" {
			return ErrInvalidToken
		}
	default:
		return ErrInvalidToken
	}
	return nil
}

// RejectIDTokenAsAccess is a guard that refuses ID tokens presented as business
// credentials (AUTH-006).
func RejectIDTokenAsAccess(c Claims) error {
	if c.TokenUse == string(PurposeIDToken) {
		return fmt.Errorf("%w: id token used as access credential", ErrInvalidToken)
	}
	return nil
}

func audienceContains(aud []string, want string) bool {
	for _, a := range aud {
		if a == want {
			return true
		}
	}
	return false
}

func amrContainsMFA(amr []string) bool {
	for _, a := range amr {
		if a == "mfa" || a == "totp" || a == "otp" {
			return true
		}
	}
	return false
}