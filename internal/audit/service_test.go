package audit

import (
	"context"
	"testing"
)

func TestRecordAndSearch(t *testing.T) {
	svc := NewService(NewMemoryRepo())
	_, err := svc.Record(context.Background(), RecordInput{TenantID: "t1", Action: "login", Decision: "allow", ActorID: "u1"})
	if err != nil {
		t.Fatal(err)
	}
	_, _ = svc.Record(context.Background(), RecordInput{TenantID: "t1", Action: "login", Decision: "deny", ActorID: "u2"})
	_, _ = svc.Record(context.Background(), RecordInput{TenantID: "t2", Action: "login", Decision: "allow", ActorID: "u3"})

	events, total, err := svc.Search(context.Background(), "t1", SearchFilter{Action: "login"}, 25, 0)
	if err != nil {
		t.Fatal(err)
	}
	if total != 2 || len(events) != 2 {
		t.Fatalf("expected 2 t1 events, got total=%d len=%d", total, len(events))
	}
}

func TestSearchTenantIsolation(t *testing.T) {
	svc := NewService(NewMemoryRepo())
	svc.Record(context.Background(), RecordInput{TenantID: "t1", Action: "a"})
	svc.Record(context.Background(), RecordInput{TenantID: "t2", Action: "a"})
	events, total, _ := svc.Search(context.Background(), "t1", SearchFilter{}, 25, 0)
	if total != 1 || events[0].TenantID != "t1" {
		t.Fatalf("tenant isolation breach: %+v", events)
	}
}

func TestRecordValidation(t *testing.T) {
	svc := NewService(NewMemoryRepo())
	if _, err := svc.Record(context.Background(), RecordInput{Action: "x"}); err == nil {
		t.Fatal("missing tenant must be rejected")
	}
	if _, err := svc.Record(context.Background(), RecordInput{TenantID: "t"}); err == nil {
		t.Fatal("missing action must be rejected")
	}
}

func TestSearchPagination(t *testing.T) {
	svc := NewService(NewMemoryRepo())
	for i := 0; i < 5; i++ {
		svc.Record(context.Background(), RecordInput{TenantID: "t1", Action: "a"})
	}
	page, total, _ := svc.Search(context.Background(), "t1", SearchFilter{}, 2, 2)
	if total != 5 || len(page) != 2 {
		t.Fatalf("expected page of 2 of 5, got len=%d total=%d", len(page), total)
	}
}

func TestFilterByDecision(t *testing.T) {
	svc := NewService(NewMemoryRepo())
	svc.Record(context.Background(), RecordInput{TenantID: "t1", Action: "a", Decision: "allow"})
	svc.Record(context.Background(), RecordInput{TenantID: "t1", Action: "a", Decision: "deny"})
	events, total, _ := svc.Search(context.Background(), "t1", SearchFilter{Decision: "deny"}, 25, 0)
	if total != 1 || events[0].Decision != "deny" {
		t.Fatalf("decision filter failed: %+v", events)
	}
}