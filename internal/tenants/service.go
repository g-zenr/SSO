// Package tenants implements tenant and membership management. Every operation
// runs within a transaction that sets the tenant context so RLS enforces
// isolation (TEN-001/002/006). Tenant context is never trusted from the client
// without a server-side membership check.
package tenants

import (
	"context"
	"errors"
	"time"
)

// ErrNotFound indicates a missing tenant.
var ErrNotFound = errors.New("tenants: not found")

// Tenant is a tenant record.
type Tenant struct {
	ID        string    `json:"id"`
	Slug      string    `json:"slug"`
	Name      string    `json:"name"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}

// Repository persists tenants and memberships. Implementations MUST set the
// transaction-local tenant context before tenant-scoped queries.
type Repository interface {
	Create(ctx context.Context, t Tenant) (Tenant, error)
	Get(ctx context.Context, id string) (Tenant, error)
	List(ctx context.Context) ([]Tenant, error)
	// SetMembershipActive verifies/records a profile's active membership.
	IsActiveMember(ctx context.Context, tenantID, profileID string) (bool, error)
}

// Service coordinates tenant operations with authorization checks.
type Service struct {
	repo Repository
}

// NewService builds a tenant service.
func NewService(repo Repository) *Service { return &Service{repo: repo} }

// Create provisions a tenant. Caller must be a platform administrator (enforced
// at the HTTP layer via authorization).
func (s *Service) Create(ctx context.Context, slug, name string) (Tenant, error) {
	if slug == "" || name == "" {
		return Tenant{}, errors.New("tenants: slug and name required")
	}
	return s.repo.Create(ctx, Tenant{Slug: slug, Name: name, Status: "active"})
}

// Get returns a tenant the caller may read (RLS + membership enforced below).
func (s *Service) Get(ctx context.Context, tenantID, profileID string) (Tenant, error) {
	ok, err := s.repo.IsActiveMember(ctx, tenantID, profileID)
	if err != nil {
		return Tenant{}, err
	}
	if !ok {
		// Do not reveal existence to non-members.
		return Tenant{}, ErrNotFound
	}
	return s.repo.Get(ctx, tenantID)
}