package sessions

import (
	"context"
	"testing"
	"time"
)

func TestSessionLifecycle(t *testing.T) {
	svc := NewService(NewMemoryRepo())
	s, err := svc.Create(context.Background(), "t1", "u1", "app-a", time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	active, _ := svc.IsActive(context.Background(), "t1", s.ID)
	if !active {
		t.Fatal("new session must be active")
	}
}

func TestRevokedSessionDenied(t *testing.T) {
	svc := NewService(NewMemoryRepo())
	s, _ := svc.Create(context.Background(), "t1", "u1", "app-a", time.Hour)
	if err := svc.Revoke(context.Background(), "t1", s.ID); err != nil {
		t.Fatal(err)
	}
	active, _ := svc.IsActive(context.Background(), "t1", s.ID)
	if active {
		t.Fatal("AUTH-007: revoked session must be denied within window")
	}
}

func TestExpiredSessionDenied(t *testing.T) {
	repo := NewMemoryRepo()
	svc := NewService(repo)
	clock := time.Now()
	svc.now = func() time.Time { return clock }
	s, _ := svc.Create(context.Background(), "t1", "u1", "app-a", time.Hour)
	clock = clock.Add(2 * time.Hour) // advance beyond expiry
	active, _ := svc.IsActive(context.Background(), "t1", s.ID)
	if active {
		t.Fatal("expired session must be denied")
	}
}

func TestSessionTenantIsolation(t *testing.T) {
	svc := NewService(NewMemoryRepo())
	s, _ := svc.Create(context.Background(), "t1", "u1", "app-a", time.Hour)
	if _, err := svc.repo.Get(context.Background(), "t2", s.ID); err == nil {
		t.Fatal("cross-tenant session access must fail")
	}
}

func TestRevocationWindowDocumented(t *testing.T) {
	if RevocationWindow > 5*time.Minute {
		t.Fatal("revocation window should be bounded and documented")
	}
}