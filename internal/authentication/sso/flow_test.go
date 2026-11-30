package sso

import (
	"errors"
	"testing"
)

func TestBuildAuthorizeHasPKCEAndState(t *testing.T) {
	req, err := BuildAuthorize(Config{Issuer: "https://issuer.example", ClientID: "client-a", RedirectURI: "https://app/cb"})
	if err != nil {
		t.Fatal(err)
	}
	if req.State == "" || req.Nonce == "" || req.PKCEChallenge == "" || req.PKCEVerifier == "" {
		t.Fatal("missing required flow parameters")
	}
	if req.PKCEVerifier == req.PKCEChallenge {
		t.Fatal("verifier and challenge must differ")
	}
}

func TestValidateCallbackValid(t *testing.T) {
	req, _ := BuildAuthorize(Config{Issuer: "https://i", ClientID: "c", RedirectURI: "https://a/cb"})
	if err := ValidateCallback(req, req.State, req.PKCEVerifier); err != nil {
		t.Fatalf("expected valid callback, got %v", err)
	}
}

func TestInvalidStateRejected(t *testing.T) {
	req, _ := BuildAuthorize(Config{Issuer: "https://i", ClientID: "c", RedirectURI: "https://a/cb"})
	if err := ValidateCallback(req, "wrong", req.PKCEVerifier); !errors.Is(err, ErrInvalidState) {
		t.Fatal("SSO-006: invalid state must be rejected")
	}
}

func TestInvalidPKCERejected(t *testing.T) {
	req, _ := BuildAuthorize(Config{Issuer: "https://i", ClientID: "c", RedirectURI: "https://a/cb"})
	if err := ValidateCallback(req, req.State, "wrong-verifier"); !errors.Is(err, ErrInvalidPKCE) {
		t.Fatal("SSO-004: invalid PKCE verifier must be rejected")
	}
}

func TestBuildRequiresConfig(t *testing.T) {
	if _, err := BuildAuthorize(Config{}); !errors.Is(err, ErrInvalidConfig) {
		t.Fatal("empty config must be rejected")
	}
}