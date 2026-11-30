package governance

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestCreateAndApprove(t *testing.T) {
	svc := NewService(NewMemoryRepo())
	r, err := svc.Create(context.Background(), "t1", "requester", CreateInput{RoleID: "role-1", Reason: "need", TTL: time.Hour})
	if err != nil || r.Status != "pending" {
		t.Fatalf("create: %+v err=%v", r, err)
	}
	if r.ExpiresAt == nil {
		t.Fatal("expected expiry for temporary access")
	}
	// Self-approval denied.
	if _, err := svc.Approve(context.Background(), "t1", "requester", r.ID); !errors.Is(err, ErrSelfApproval) {
		t.Fatal("self-approval must be denied")
	}
	approved, err := svc.Approve(context.Background(), "t1", "approver", r.ID)
	if err != nil || approved.Status != "approved" || approved.ApproverID != "approver" {
		t.Fatalf("approve: %+v err=%v", approved, err)
	}
}

func TestReject(t *testing.T) {
	svc := NewService(NewMemoryRepo())
	r, _ := svc.Create(context.Background(), "t1", "requester", CreateInput{RoleID: "role-1"})
	rejected, err := svc.Reject(context.Background(), "t1", "approver", r.ID)
	if err != nil || rejected.Status != "rejected" {
		t.Fatalf("reject: %+v err=%v", rejected, err)
	}
}

func TestDoubleApprovalConflict(t *testing.T) {
	svc := NewService(NewMemoryRepo())
	r, _ := svc.Create(context.Background(), "t1", "requester", CreateInput{RoleID: "role-1"})
	svc.Approve(context.Background(), "t1", "approver", r.ID)
	if _, err := svc.Approve(context.Background(), "t1", "approver", r.ID); !errors.Is(err, ErrConflict) {
		t.Fatal("double approval must conflict")
	}
}

func TestTenantIsolation(t *testing.T) {
	svc := NewService(NewMemoryRepo())
	r, _ := svc.Create(context.Background(), "t1", "requester", CreateInput{RoleID: "role-1"})
	if _, err := svc.Get(context.Background(), "t2", r.ID); !errors.Is(err, ErrNotFound) {
		t.Fatal("cross-tenant get must be denied")
	}
}

func (s *Service) Get(ctx context.Context, tenantID, id string) (AccessRequest, error) {
	return s.repo.Get(ctx, tenantID, id)
}