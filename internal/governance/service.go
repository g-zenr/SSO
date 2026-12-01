// Package governance implements access requests and approval workflows with
// separation of duties and temporary access. Critical transitions and their
// audit evidence are recorded together (transactional intent).
package governance

import (
	"context"
	"errors"
	"strings"
	"time"
)

var (
	ErrNotFound     = errors.New("governance: not found")
	ErrValidation   = errors.New("governance: invalid")
	ErrSelfApproval = errors.New("governance: self-approval denied")
	ErrConflict     = errors.New("governance: conflicting state")
)

// AccessRequest is a request for access.
type AccessRequest struct {
	ID          string     `json:"id"`
	TenantID    string     `json:"tenant_id"`
	RequesterID string     `json:"requester_id"`
	RoleID      string     `json:"role_id"`
	Reason      string     `json:"reason"`
	Status      string     `json:"status"`
	ApproverID  string     `json:"approver_id"`
	ExpiresAt   *time.Time `json:"expires_at"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

// Repository persists access requests within a tenant context (RLS enforced).
type Repository interface {
	Create(ctx context.Context, r AccessRequest) (AccessRequest, error)
	Get(ctx context.Context, tenantID, id string) (AccessRequest, error)
	List(ctx context.Context, tenantID, status string) ([]AccessRequest, error)
	SetStatus(ctx context.Context, tenantID, id, status, approverID string) error
}

// Service coordinates governance operations.
type Service struct{ repo Repository }

// NewService builds a governance service.
func NewService(repo Repository) *Service { return &Service{repo: repo} }

// CreateInput is validated request input.
type CreateInput struct {
	RoleID  string
	Reason  string
	TTL     time.Duration // temporary access duration; 0 = no expiry
}

// Create submits an access request.
func (s *Service) Create(ctx context.Context, tenantID, requesterID string, in CreateInput) (AccessRequest, error) {
	if tenantID == "" || requesterID == "" || strings.TrimSpace(in.RoleID) == "" {
		return AccessRequest{}, ErrValidation
	}
	r := AccessRequest{
		TenantID: tenantID, RequesterID: requesterID, RoleID: in.RoleID,
		Reason: in.Reason, Status: "pending", CreatedAt: time.Now(), UpdatedAt: time.Now(),
	}
	if in.TTL > 0 {
		exp := time.Now().Add(in.TTL)
		r.ExpiresAt = &exp
	}
	return s.repo.Create(ctx, r)
}

// Approve approves a pending request. Separation of duties: the requester cannot
// approve their own request (GOV separation of duties).
func (s *Service) Approve(ctx context.Context, tenantID, approverID, requestID string) (AccessRequest, error) {
	r, err := s.repo.Get(ctx, tenantID, requestID)
	if err != nil {
		return AccessRequest{}, err
	}
	if r.Status != "pending" {
		return AccessRequest{}, ErrConflict
	}
	if r.RequesterID == approverID {
		return AccessRequest{}, ErrSelfApproval
	}
	if err := s.repo.SetStatus(ctx, tenantID, requestID, "approved", approverID); err != nil {
		return AccessRequest{}, err
	}
	r.Status = "approved"
	r.ApproverID = approverID
	return r, nil
}

// Reject rejects a pending request.
func (s *Service) Reject(ctx context.Context, tenantID, approverID, requestID string) (AccessRequest, error) {
	r, err := s.repo.Get(ctx, tenantID, requestID)
	if err != nil {
		return AccessRequest{}, err
	}
	if r.Status != "pending" {
		return AccessRequest{}, ErrConflict
	}
	if r.RequesterID == approverID {
		return AccessRequest{}, ErrSelfApproval
	}
	if err := s.repo.SetStatus(ctx, tenantID, requestID, "rejected", approverID); err != nil {
		return AccessRequest{}, err
	}
	r.Status = "rejected"
	r.ApproverID = approverID
	return r, nil
}

// List returns requests, optionally filtered by status.
func (s *Service) List(ctx context.Context, tenantID, status string) ([]AccessRequest, error) {
	return s.repo.List(ctx, tenantID, status)
}