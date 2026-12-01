//go:build integration

package integration

import (
	"context"
	"testing"
	"time"

	"github.com/g-zenr/SSO/internal/audit"
	"github.com/g-zenr/SSO/internal/orgs"
	"github.com/g-zenr/SSO/internal/policy"
	"github.com/g-zenr/SSO/internal/sessions"
	"github.com/g-zenr/SSO/internal/testdb"
)

func TestOrgsRLS(t *testing.T) {
	testdb.Reset(t, adminURL)
	seed(t)
	repo := orgs.NewPGRepo(pool(t, runtimeURL))
	ctx := context.Background()
	ta := "10000000-0000-0000-0000-000000000001"
	tb := "10000000-0000-0000-0000-000000000002"

	g, err := repo.CreateGroup(ctx, orgs.Group{TenantID: ta, Name: "eng"})
	if err != nil {
		t.Fatalf("create group: %v", err)
	}
	if err := repo.AddGroupMember(ctx, ta, g.ID, "00000000-0000-0000-0000-000000000001"); err != nil {
		t.Fatalf("add member: %v", err)
	}
	// Cross-tenant member add denied by RLS.
	if err := repo.AddGroupMember(ctx, tb, g.ID, "00000000-0000-0000-0000-000000000002"); err == nil {
		t.Fatal("cross-tenant member add must fail under RLS")
	}
	groups, _ := repo.ListGroups(ctx, ta)
	if len(groups) != 1 {
		t.Fatalf("expected 1 group, got %d", len(groups))
	}
}

func TestPolicyPersistAndRLS(t *testing.T) {
	testdb.Reset(t, adminURL)
	seed(t)
	repo := policy.NewPGRepo(pool(t, runtimeURL))
	ctx := context.Background()
	ta := "10000000-0000-0000-0000-000000000001"

	p, err := repo.CreatePolicy(ctx, policy.Policy{TenantID: ta, Key: "p1", Name: "P1"})
	if err != nil {
		t.Fatalf("create policy: %v", err)
	}
	n, _ := repo.NextVersion(ctx, ta, p.ID)
	v, err := repo.CreateVersion(ctx, ta, policy.Version{PolicyID: p.ID, Version: n + 1, Conditions: []policy.Condition{{Attribute: "attributes.x", Operator: "eq", Value: "y"}}, RegoSource: "package x", Status: "draft"})
	if err != nil {
		t.Fatalf("create version: %v", err)
	}
	if err := repo.SetVersionStatus(ctx, ta, v.ID, "approved"); err != nil {
		t.Fatal(err)
	}
	if err := repo.SetVersionStatus(ctx, ta, v.ID, "published"); err != nil {
		t.Fatal(err)
	}
	pub, err := repo.GetPublished(ctx, ta, p.ID)
	if err != nil || pub.ID != v.ID {
		t.Fatalf("get published: %+v err=%v", pub, err)
	}
	if _, err := repo.GetPolicy(ctx, "10000000-0000-0000-0000-000000000002", p.ID); err == nil {
		t.Fatal("cross-tenant policy read must fail")
	}
}

func TestAuditAppendOnlyAndSearch(t *testing.T) {
	testdb.Reset(t, adminURL)
	seed(t)
	repo := audit.NewPGRepo(pool(t, runtimeURL))
	ctx := context.Background()
	ta := "10000000-0000-0000-0000-000000000001"

	e, err := repo.Append(ctx, audit.Event{TenantID: ta, Action: "login", Decision: "allow", ActorID: "00000000-0000-0000-0000-000000000001", Metadata: map[string]any{}})
	if err != nil {
		t.Fatalf("append: %v", err)
	}
	if e.ID == "" {
		t.Fatal("expected event id")
	}
	events, total, err := repo.Search(ctx, ta, audit.SearchFilter{Action: "login"}, 25, 0)
	if err != nil || total != 1 || len(events) != 1 {
		t.Fatalf("search: total=%d len=%d err=%v", total, len(events), err)
	}
	_, totalB, _ := repo.Search(ctx, "10000000-0000-0000-0000-000000000002", audit.SearchFilter{}, 25, 0)
	if totalB != 0 {
		t.Fatal("cross-tenant audit search must be empty")
	}
}

func TestSessionPersistAndRevocation(t *testing.T) {
	testdb.Reset(t, adminURL)
	seed(t)
	repo := sessions.NewPGRepo(pool(t, runtimeURL))
	ctx := context.Background()
	ta := "10000000-0000-0000-0000-000000000001"

	s, err := repo.Create(ctx, sessions.Session{TenantID: ta, SubjectID: "u1", Application: "app-a", CreatedAt: time.Now(), ExpiresAt: time.Now().Add(time.Hour)})
	if err != nil {
		t.Fatalf("create session: %v", err)
	}
	got, err := repo.Get(ctx, ta, s.ID)
	if err != nil || got.RevokedAt != nil {
		t.Fatalf("get session: %+v err=%v", got, err)
	}
	if err := repo.Revoke(ctx, ta, s.ID); err != nil {
		t.Fatal(err)
	}
	got2, _ := repo.Get(ctx, ta, s.ID)
	if got2.RevokedAt == nil {
		t.Fatal("session must be revoked")
	}
	if _, err := repo.Get(ctx, "10000000-0000-0000-0000-000000000002", s.ID); err == nil {
		t.Fatal("cross-tenant session get must fail")
	}
}