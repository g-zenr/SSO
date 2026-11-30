// Package identity manages account lifecycle using Supabase Auth as the
// credential authority. This package never stores passwords; it maps immutable
// provider identities (issuer+subject) to local profiles.
package identity

import (
	"context"
	"errors"
	"time"
)

// ErrNotFound indicates no such profile.
var ErrNotFound = errors.New("identity: not found")

// Profile is the local account record (1:1 with a Supabase Auth user).
type Profile struct {
	ID          string
	DisplayName string
	Status      string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// ProviderIdentity maps an immutable issuer+subject to a profile. Email is never
// used as a stable key (ID-01).
type ProviderIdentity struct {
	Issuer    string
	Subject   string
	ProfileID string
}

// AuthProvider is the credential authority abstraction (Supabase Auth). All
// methods are server-side; no secret is ever exposed to callers' clients.
type AuthProvider interface {
	// GetUserByIdentity resolves a user by immutable issuer+subject.
	GetUserByIdentity(ctx context.Context, issuer, subject string) (userID string, err error)
	// CreateUser provisions a new auth user (registration/invitation).
	CreateUser(ctx context.Context, email string, metadata map[string]any) (userID string, err error)
	// SetUserStatus activates or suspends an account.
	SetUserStatus(ctx context.Context, userID string, active bool) error
	// DeleteUser removes an account (deletion workflow).
	DeleteUser(ctx context.Context, userID string) error
}

// Service coordinates identity lifecycle with the auth provider and a profile
// store. Implementations of ProfileStore are provided by the persistence layer.
type Service struct {
	auth    AuthProvider
	store   ProfileStore
}

// ProfileStore persists local profiles.
type ProfileStore interface {
	Upsert(ctx context.Context, p Profile) error
	Get(ctx context.Context, id string) (Profile, error)
	SetStatus(ctx context.Context, id, status string) error
}

// NewService builds an identity service.
func NewService(auth AuthProvider, store ProfileStore) *Service {
	return &Service{auth: auth, store: store}
}

// Register creates an auth user and a local profile. It does not log or return
// credentials. Account enumeration is minimized by generic errors.
func (s *Service) Register(ctx context.Context, email, displayName string) (Profile, error) {
	userID, err := s.auth.CreateUser(ctx, email, map[string]any{"display_name": displayName})
	if err != nil {
		return Profile{}, errors.New("identity: registration failed")
	}
	p := Profile{ID: userID, DisplayName: displayName, Status: "active", CreatedAt: time.Now(), UpdatedAt: time.Now()}
	if err := s.store.Upsert(ctx, p); err != nil {
		return Profile{}, errors.New("identity: profile persistence failed")
	}
	return p, nil
}

// Suspend disables an account at the provider and locally (ID-04).
func (s *Service) Suspend(ctx context.Context, userID string) error {
	if err := s.auth.SetUserStatus(ctx, userID, false); err != nil {
		return errors.New("identity: suspend failed")
	}
	return s.store.SetStatus(ctx, userID, "suspended")
}

// ResolveProfile returns the local profile for an authenticated provider subject.
func (s *Service) ResolveProfile(ctx context.Context, issuer, subject string) (Profile, error) {
	userID, err := s.auth.GetUserByIdentity(ctx, issuer, subject)
	if err != nil {
		return Profile{}, ErrNotFound
	}
	p, err := s.store.Get(ctx, userID)
	if err != nil {
		return Profile{}, ErrNotFound
	}
	if p.Status != "active" {
		return Profile{}, errors.New("identity: account not active")
	}
	return p, nil
}