// Package sso implements provider-backed OIDC authorization-code + PKCE S256
// flows: authorization URL construction, state/nonce/PKCE handling, and callback
// validation. It does not build a homemade OAuth server; it drives Supabase Auth
// as the provider (OIDC_ISSUER).
package sso

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"net/url"
	"strings"
)

var (
	ErrInvalidState  = errors.New("sso: invalid state")
	ErrInvalidNonce  = errors.New("sso: invalid nonce")
	ErrInvalidPKCE   = errors.New("sso: invalid pkce")
	ErrInvalidConfig = errors.New("sso: invalid config")
)

// Config is the OIDC client configuration for one application.
type Config struct {
	Issuer       string
	ClientID     string
	RedirectURI  string
	Scopes       []string
}

// AuthorizeRequest is the built authorization request.
type AuthorizeRequest struct {
	URL                   string
	State                 string
	Nonce                 string
	PKCEVerifier          string
	PKCEChallenge         string
}

func randToken(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}

// NewPKCEPair returns a S256 verifier and its challenge.
func NewPKCEPair() (verifier, challenge string) {
	verifier = randToken(48)
	sum := sha256.Sum256([]byte(verifier))
	challenge = base64.RawURLEncoding.EncodeToString(sum[:])
	return verifier, challenge
}

// BuildAuthorize constructs the provider authorization URL with state, nonce,
// and PKCE S256 (SSO-002/006).
func BuildAuthorize(cfg Config) (AuthorizeRequest, error) {
	if cfg.Issuer == "" || cfg.ClientID == "" || cfg.RedirectURI == "" {
		return AuthorizeRequest{}, ErrInvalidConfig
	}
	verifier, challenge := NewPKCEPair()
	state := randToken(24)
	nonce := randToken(24)
	scopes := cfg.Scopes
	if len(scopes) == 0 {
		scopes = []string{"openid", "profile", "email"}
	}
	u, err := url.Parse(strings.TrimRight(cfg.Issuer, "/") + "/authorize")
	if err != nil {
		return AuthorizeRequest{}, err
	}
	q := u.Query()
	q.Set("response_type", "code")
	q.Set("client_id", cfg.ClientID)
	q.Set("redirect_uri", cfg.RedirectURI)
	q.Set("scope", strings.Join(scopes, " "))
	q.Set("state", state)
	q.Set("nonce", nonce)
	q.Set("code_challenge", challenge)
	q.Set("code_challenge_method", "S256")
	u.RawQuery = q.Encode()
	return AuthorizeRequest{
		URL: u.String(), State: state, Nonce: nonce,
		PKCEVerifier: verifier, PKCEChallenge: challenge,
	}, nil
}

// ValidateCallback validates state, and PKCE verifier/challenge on the callback.
func ValidateCallback(req AuthorizeRequest, callbackState, verifier string) error {
	if req.State == "" || callbackState != req.State {
		return ErrInvalidState // SSO-006
	}
	_, challenge := NewPKCEPairFromVerifier(verifier)
	if challenge != req.PKCEChallenge || verifier != req.PKCEVerifier {
		return ErrInvalidPKCE // SSO-004
	}
	return nil
}

// NewPKCEPairFromVerifier derives the challenge for a given verifier.
func NewPKCEPairFromVerifier(verifier string) (string, string) {
	sum := sha256.Sum256([]byte(verifier))
	return verifier, base64.RawURLEncoding.EncodeToString(sum[:])
}