package identity

import (
	"context"
	"errors"
	"testing"
)

type fakeAuth struct {
	users  map[string]string // userID -> email
	byID   map[string]string // userID -> subject
	active map[string]bool
}

func newFakeAuth() *fakeAuth {
	return &fakeAuth{users: map[string]string{}, byID: map[string]string{}, active: map[string]bool{}}
}

func (f *fakeAuth) GetUserByIdentity(ctx context.Context, issuer, subject string) (string, error) {
	for id, s := range f.byID {
		if s == subject {
			return id, nil
		}
	}
	return "", errors.New("not found")
}
func (f *fakeAuth) CreateUser(ctx context.Context, email string, m map[string]any) (string, error) {
	id := "user-" + email
	f.users[id] = email
	f.byID[id] = "sub-" + email
	f.active[id] = true
	return id, nil
}
func (f *fakeAuth) SetUserStatus(ctx context.Context, userID string, active bool) error {
	f.active[userID] = active
	return nil
}
func (f *fakeAuth) DeleteUser(ctx context.Context, userID string) error { return nil }

type memStore struct{ m map[string]Profile }

func newMemStore() *memStore { return &memStore{m: map[string]Profile{}} }
func (s *memStore) Upsert(ctx context.Context, p Profile) error { s.m[p.ID] = p; return nil }
func (s *memStore) Get(ctx context.Context, id string) (Profile, error) {
	p, ok := s.m[id]
	if !ok {
		return Profile{}, ErrNotFound
	}
	return p, nil
}
func (s *memStore) SetStatus(ctx context.Context, id, status string) error {
	p := s.m[id]
	p.Status = status
	s.m[id] = p
	return nil
}

func TestRegisterCreatesProfile(t *testing.T) {
	svc := NewService(newFakeAuth(), newMemStore())
	p, err := svc.Register(context.Background(), "alice@example.test", "Alice")
	if err != nil {
		t.Fatal(err)
	}
	if p.Status != "active" || p.DisplayName != "Alice" {
		t.Fatalf("unexpected profile %+v", p)
	}
}

func TestSuspendDeniesResolution(t *testing.T) {
	auth := newFakeAuth()
	svc := NewService(auth, newMemStore())
	p, _ := svc.Register(context.Background(), "bob@example.test", "Bob")
	if err := svc.Suspend(context.Background(), p.ID); err != nil {
		t.Fatal(err)
	}
	_, err := svc.ResolveProfile(context.Background(), "iss", "sub-bob@example.test")
	if err == nil {
		t.Fatal("suspended account must not resolve")
	}
}

func TestResolveUnknownDenies(t *testing.T) {
	svc := NewService(newFakeAuth(), newMemStore())
	_, err := svc.ResolveProfile(context.Background(), "iss", "nobody")
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestRegisterFailureIsGeneric(t *testing.T) {
	// Provider error must not leak details (enumeration minimization).
	svc := NewService(&errAuth{}, newMemStore())
	_, err := svc.Register(context.Background(), "x@example.test", "X")
	if err == nil || err.Error() != "identity: registration failed" {
		t.Fatalf("expected generic error, got %v", err)
	}
}

type errAuth struct{}

func (errAuth) GetUserByIdentity(ctx context.Context, i, s string) (string, error) {
	return "", errors.New("boom")
}
func (errAuth) CreateUser(ctx context.Context, e string, m map[string]any) (string, error) {
	return "", errors.New("db exploded with secret detail")
}
func (errAuth) SetUserStatus(ctx context.Context, id string, a bool) error { return nil }
func (errAuth) DeleteUser(ctx context.Context, id string) error           { return nil }