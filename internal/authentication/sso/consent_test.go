package sso

import (
	"context"
	"errors"
	"testing"
)

func TestConsentApprovalAllows(t *testing.T) {
	store := NewMemoryConsentStore()
	ctx := context.Background()
	_, err := RecordConsent(ctx, store, "t1", "u1", "app-a", []string{"openid"}, true)
	if err != nil {
		t.Fatal(err)
	}
	if err := CheckConsent(ctx, store, "t1", "u1", "app-a"); err != nil {
		t.Fatalf("approved consent must allow, got %v", err)
	}
}

func TestConsentDenialBlocks(t *testing.T) {
	store := NewMemoryConsentStore()
	ctx := context.Background()
	_, _ = RecordConsent(ctx, store, "t1", "u1", "app-a", []string{"openid"}, false)
	if err := CheckConsent(ctx, store, "t1", "u1", "app-a"); !errors.Is(err, ErrConsentDenied) {
		t.Fatal("SSO-005: denied consent must not issue access")
	}
}

func TestMissingConsentBlocks(t *testing.T) {
	store := NewMemoryConsentStore()
	if err := CheckConsent(context.Background(), store, "t1", "u1", "app-a"); !errors.Is(err, ErrConsentNotFound) {
		t.Fatal("missing consent must block")
	}
}

func TestConsentTenantIsolation(t *testing.T) {
	store := NewMemoryConsentStore()
	ctx := context.Background()
	RecordConsent(ctx, store, "t1", "u1", "app-a", []string{"openid"}, true)
	// Same subject/application in another tenant must not inherit consent.
	if err := CheckConsent(ctx, store, "t2", "u1", "app-a"); !errors.Is(err, ErrConsentNotFound) {
		t.Fatal("consent must be tenant-scoped")
	}
}