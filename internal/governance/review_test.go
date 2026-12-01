package governance

import (
	"context"
	"testing"
)

func TestCreateAndCompleteReview(t *testing.T) {
	svc := NewReviewService(NewMemoryReviewRepo())
	r, err := svc.CreateReview(context.Background(), "t1", "Q1 review", "reviewer-1")
	if err != nil || r.Status != "active" {
		t.Fatalf("create review: %+v err=%v", r, err)
	}
	completed, err := svc.CompleteReview(context.Background(), "t1", "reviewer-1", r.ID, map[string]string{"req-1": "approved"})
	if err != nil || completed.Status != "completed" {
		t.Fatalf("complete: %+v err=%v", completed, err)
	}
	// Double completion must fail (concurrency/idempotency).
	if _, err := svc.CompleteReview(context.Background(), "t1", "reviewer-1", r.ID, nil); err == nil {
		t.Fatal("double completion must fail")
	}
}

func TestReviewTenantIsolation(t *testing.T) {
	svc := NewReviewService(NewMemoryReviewRepo())
	r, _ := svc.CreateReview(context.Background(), "t1", "review", "rev")
	if _, err := svc.repo.GetReview(context.Background(), "t2", r.ID); err == nil {
		t.Fatal("cross-tenant review access must fail")
	}
}

func TestReviewValidation(t *testing.T) {
	svc := NewReviewService(NewMemoryReviewRepo())
	if _, err := svc.CreateReview(context.Background(), "t1", "", "rev"); err == nil {
		t.Fatal("empty name must be rejected")
	}
}