package policy

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func conds() []Condition {
	return []Condition{
		{Attribute: "attributes.classification", Operator: "eq", Value: "internal"},
		{Attribute: "attributes.department", Operator: "in", Value: []any{"eng", "sales"}},
	}
}

func TestCompileProducesRego(t *testing.T) {
	src, err := Compile(conds())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(src, "package sso.tenant.policy") || !strings.Contains(src, "default allow := false") {
		t.Fatalf("unexpected rego: %s", src)
	}
}

func TestCompileRejectsBadOperator(t *testing.T) {
	_, err := Compile([]Condition{{Attribute: "x", Operator: "drop_table"}})
	if !errors.Is(err, ErrValidation) {
		t.Fatal("invalid operator must be rejected")
	}
}

func TestSimulate(t *testing.T) {
	svc := NewService(NewMemoryRepo())
	ok, err := svc.Simulate(context.Background(), "t1", conds(), map[string]any{
		"attributes": map[string]any{"classification": "internal", "department": "eng"},
	})
	if err != nil || !ok {
		t.Fatalf("expected match, ok=%v err=%v", ok, err)
	}
	ok, _ = svc.Simulate(context.Background(), "t1", conds(), map[string]any{
		"attributes": map[string]any{"classification": "public", "department": "eng"},
	})
	if ok {
		t.Fatal("non-matching attributes must not pass")
	}
}

func TestCreateDraftAndApprove(t *testing.T) {
	repo := NewMemoryRepo()
	svc := NewService(repo)
	p, v, err := svc.CreateDraft(context.Background(), "t1", "author-1", CreateDraftInput{Key: "p1", Name: "P1", Conditions: conds()})
	if err != nil {
		t.Fatal(err)
	}
	if p.Status != "draft" || v.Status != "draft" {
		t.Fatalf("expected draft, got p=%s v=%s", p.Status, v.Status)
	}
	// Self-approval denied (POL-002).
	if _, err := svc.Approve(context.Background(), "t1", "author-1", v.ID); !errors.Is(err, ErrSelfApproval) {
		t.Fatal("POL-002: self-approval must be denied")
	}
	// Another approver can approve.
	approved, err := svc.Approve(context.Background(), "t1", "approver-1", v.ID)
	if err != nil || approved.Status != "approved" {
		t.Fatalf("approve: %+v err=%v", approved, err)
	}
}

func TestPublishRequiresApproved(t *testing.T) {
	svc := NewService(NewMemoryRepo())
	_, v, _ := svc.CreateDraft(context.Background(), "t1", "a", CreateDraftInput{Key: "p", Name: "P", Conditions: conds()})
	if _, err := svc.Publish(context.Background(), "t1", v.ID); !errors.Is(err, ErrValidation) {
		t.Fatal("publishing a draft must fail")
	}
}

func TestPublishAndRollback(t *testing.T) {
	repo := NewMemoryRepo()
	svc := NewService(repo)
	p, v1, _ := svc.CreateDraft(context.Background(), "t1", "author", CreateDraftInput{Key: "p", Name: "P", Conditions: conds()})
	svc.Approve(context.Background(), "t1", "approver", v1.ID)
	pub, err := svc.Publish(context.Background(), "t1", v1.ID)
	if err != nil || pub.Status != "published" {
		t.Fatalf("publish: %+v err=%v", pub, err)
	}
	// Create a second version, approve, publish -> v1 rolled back.
	v2, _ := svc.AddVersion(context.Background(), "t1", p.ID, conds())
	svc.Approve(context.Background(), "t1", "approver", v2.ID)
	svc.Publish(context.Background(), "t1", v2.ID)
	cur, _ := repo.GetPublished(context.Background(), "t1", p.ID)
	if cur.ID != v2.ID {
		t.Fatalf("expected v2 published, got %s", cur.ID)
	}
	// Rollback should republish an approved/rolled_back version.
	rb, err := svc.Rollback(context.Background(), "t1", p.ID)
	if err != nil {
		t.Fatalf("rollback: %v", err)
	}
	if rb.Status != "published" {
		t.Fatalf("expected published after rollback, got %s", rb.Status)
	}
}

func TestInvalidConditionsRejected(t *testing.T) {
	svc := NewService(NewMemoryRepo())
	_, _, err := svc.CreateDraft(context.Background(), "t1", "a", CreateDraftInput{
		Key: "p", Name: "P", Conditions: []Condition{{Attribute: "x", Operator: "eq; drop", Value: 1}},
	})
	if !errors.Is(err, ErrValidation) {
		t.Fatal("invalid condition must be rejected")
	}
}