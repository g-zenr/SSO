// Package audit provides append-only security/decision event recording and
// tenant-scoped search. Runtime roles may INSERT and SELECT but never UPDATE or
// DELETE (AUD-001). Secret values must never be passed to Record.
package audit

import (
	"context"
	"errors"
	"time"
)

var ErrValidation = errors.New("audit: invalid")

// Event is a security or decision audit record.
type Event struct {
	ID            string
	TenantID      string
	ApplicationID string
	ActorID       string
	Action        string
	Resource      string
	Decision      string
	CorrelationID string
	PolicyVersion string
	ReasonCodes   []string
	Obligations   map[string]any
	Metadata      map[string]any
	CreatedAt     time.Time
}

// RecordInput is validated audit input. Callers MUST NOT include secrets.
type RecordInput struct {
	TenantID      string
	ApplicationID string
	ActorID       string
	Action        string
	Resource      string
	Decision      string
	CorrelationID string
	PolicyVersion string
	ReasonCodes   []string
	Obligations   map[string]any
	Metadata      map[string]any
}

// Repository appends and queries events within a tenant context (RLS enforced).
type Repository interface {
	Append(ctx context.Context, e Event) (Event, error)
	Search(ctx context.Context, tenantID string, filter SearchFilter, limit, offset int) ([]Event, int, error)
}

// SearchFilter narrows audit searches.
type SearchFilter struct {
	Action        string
	Decision      string
	ActorID       string
	CorrelationID string
	From          *time.Time
	To            *time.Time
}

// Service coordinates audit recording and search.
type Service struct{ repo Repository }

// NewService builds an audit service.
func NewService(repo Repository) *Service { return &Service{repo: repo} }

// Record appends an event. It rejects empty tenant/action (validation) and
// never logs metadata values (redaction is the caller's responsibility; this
// layer does not emit logs).
func (s *Service) Record(ctx context.Context, in RecordInput) (Event, error) {
	if in.TenantID == "" || in.Action == "" {
		return Event{}, ErrValidation
	}
	e := Event{
		TenantID: in.TenantID, ApplicationID: in.ApplicationID, ActorID: in.ActorID,
		Action: in.Action, Resource: in.Resource, Decision: in.Decision,
		CorrelationID: in.CorrelationID, PolicyVersion: in.PolicyVersion,
		ReasonCodes: in.ReasonCodes, Obligations: in.Obligations, Metadata: in.Metadata,
		CreatedAt: time.Now(),
	}
	return s.repo.Append(ctx, e)
}

// Search returns a paginated, tenant-scoped event list.
func (s *Service) Search(ctx context.Context, tenantID string, f SearchFilter, limit, offset int) ([]Event, int, error) {
	if tenantID == "" {
		return nil, 0, ErrValidation
	}
	if limit <= 0 || limit > 100 {
		limit = 25
	}
	if offset < 0 {
		offset = 0
	}
	return s.repo.Search(ctx, tenantID, f, limit, offset)
}