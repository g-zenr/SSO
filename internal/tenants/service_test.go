package tenants

import (
	"context"
	"errors"
	"testing"
)

type fakeRepo struct {
	tenants   map[string]Tenant
	members   map[string]bool // tenantID|profileID
	getErr    error
}

func newFakeRepo() *fakeRepo {
	return &fakeRepo{tenants: map[string]Tenant{}, members: map[string]bool{}}
}
func (f *fakeRepo) Create(ctx context.Context, t Tenant) (Tenant, error) {
	t.ID = "t-" + t.Slug
	f.tenants[t.ID] = t
	return t, nil
}
func (f *fakeRepo) Get(ctx context.Context, id string) (Tenant, error) {
	if f.getErr != nil {
		return Tenant{}, f.getErr
	}
	t, ok := f.tenants[id]
	if !ok {
		return Tenant{}, ErrNotFound
	}
	return t, nil
}
func (f *fakeRepo) List(ctx context.Context) ([]Tenant, error) {
	var out []Tenant
	for _, t := range f.tenants {
		out = append(out, t)
	}
	return out, nil
}
func (f *fakeRepo) IsActiveMember(ctx context.Context, tenantID, profileID string) (bool, error) {
	return f.members[tenantID+"|"+profileID], nil
}

func TestCreateTenant(t *testing.T) {
	svc := NewService(newFakeRepo())
	created, err := svc.Create(context.Background(), "acme", "Acme")
	if err != nil || created.Slug != "acme" {
		t.Fatalf("create: %+v err=%v", created, err)
	}
}

func TestCreateRequiresFields(t *testing.T) {
	svc := NewService(newFakeRepo())
	if _, err := svc.Create(context.Background(), "", ""); err == nil {
		t.Fatal("expected validation error")
	}
}

func TestGetDeniedForNonMember(t *testing.T) {
	repo := newFakeRepo()
	svc := NewService(repo)
	created, _ := svc.Create(context.Background(), "acme", "Acme")
	// Non-member must not learn existence (TEN-001).
	if _, err := svc.Get(context.Background(), created.ID, "outsider"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound for non-member, got %v", err)
	}
}

func TestGetAllowedForMember(t *testing.T) {
	repo := newFakeRepo()
	svc := NewService(repo)
	created, _ := svc.Create(context.Background(), "acme", "Acme")
	repo.members[created.ID+"|user-1"] = true
	got, err := svc.Get(context.Background(), created.ID, "user-1")
	if err != nil || got.ID != created.ID {
		t.Fatalf("get: %+v err=%v", got, err)
	}
}