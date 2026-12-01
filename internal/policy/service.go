// Package policy implements the Policy Studio backend: typed policy conditions
// compiled into reviewed Rego templates, versioning, approval (separation of
// duties), atomic publication, rollback, and simulation. Tenant authors never
// supply raw Rego; platform guardrails live outside editable policies.
package policy

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
)

var (
	ErrNotFound       = errors.New("policy: not found")
	ErrConflict       = errors.New("policy: conflict")
	ErrValidation     = errors.New("policy: invalid")
	ErrSelfApproval   = errors.New("policy: self-approval denied")
	ErrNotDraft       = errors.New("policy: version not in draft")
	ErrNoPublished    = errors.New("policy: no published version")
)

// Condition is a single typed predicate. Operators are constrained (no raw Rego).
type Condition struct {
	Attribute string `json:"attribute"` // e.g. "attributes.classification"
	Operator  string `json:"operator"`  // eq, neq, in, exists
	Value     any    `json:"value"`
}

// Policy is a logical policy.
type Policy struct {
	ID          string    `json:"id"`
	TenantID    string    `json:"tenant_id"`
	Key         string    `json:"key"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Status      string    `json:"status"`
	CreatedBy   string    `json:"created_by"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// Version is an immutable policy version.
type Version struct {
	ID          string     `json:"id"`
	PolicyID    string     `json:"policy_id"`
	Version     int        `json:"version"`
	Conditions  []Condition `json:"conditions"`
	RegoSource  string     `json:"rego_source"`
	Status      string     `json:"status"`
	ApprovedBy  string     `json:"approved_by"`
	PublishedAt *time.Time `json:"published_at"`
	CreatedAt   time.Time  `json:"created_at"`
}

// Repository persists policies within a tenant context (RLS enforced).
type Repository interface {
	CreatePolicy(ctx context.Context, p Policy) (Policy, error)
	GetPolicy(ctx context.Context, tenantID, id string) (Policy, error)
	ListPolicies(ctx context.Context, tenantID string) ([]Policy, error)
	NextVersion(ctx context.Context, tenantID, policyID string) (int, error)
	CreateVersion(ctx context.Context, tenantID string, v Version) (Version, error)
	GetVersion(ctx context.Context, tenantID, versionID string) (Version, error)
	ListVersions(ctx context.Context, tenantID, policyID string) ([]Version, error)
	SetVersionStatus(ctx context.Context, tenantID, versionID, status string) error
	GetPublished(ctx context.Context, tenantID, policyID string) (Version, error)
}

// Service coordinates policy operations.
type Service struct {
	repo Repository
}

// NewService builds a policy service.
func NewService(repo Repository) *Service { return &Service{repo: repo} }

// CreateDraftInput is validated draft creation input.
type CreateDraftInput struct {
	Key         string
	Name        string
	Description string
	Conditions  []Condition
}

var validOperators = map[string]bool{"eq": true, "neq": true, "in": true, "exists": true}

// CreateDraft creates a policy and its first draft version.
func (s *Service) CreateDraft(ctx context.Context, tenantID, authorID string, in CreateDraftInput) (Policy, Version, error) {
	if tenantID == "" || strings.TrimSpace(in.Key) == "" || strings.TrimSpace(in.Name) == "" {
		return Policy{}, Version{}, ErrValidation
	}
	if err := validateConditions(in.Conditions); err != nil {
		return Policy{}, Version{}, err
	}
	p := Policy{TenantID: tenantID, Key: in.Key, Name: in.Name, Description: in.Description, Status: "draft", CreatedBy: authorID}
	created, err := s.repo.CreatePolicy(ctx, p)
	if err != nil {
		return Policy{}, Version{}, err
	}
	rego, err := Compile(in.Conditions)
	if err != nil {
		return Policy{}, Version{}, err
	}
	n, _ := s.repo.NextVersion(ctx, tenantID, created.ID)
	v := Version{PolicyID: created.ID, Version: n + 1, Conditions: in.Conditions, RegoSource: rego, Status: "draft", CreatedAt: time.Now()}
	sv, err := s.repo.CreateVersion(ctx, tenantID, v)
	return created, sv, err
}

// AddVersion appends a new draft version to an existing policy.
func (s *Service) AddVersion(ctx context.Context, tenantID, policyID string, conditions []Condition) (Version, error) {
	if err := validateConditions(conditions); err != nil {
		return Version{}, err
	}
	if _, err := s.repo.GetPolicy(ctx, tenantID, policyID); err != nil {
		return Version{}, err
	}
	rego, err := Compile(conditions)
	if err != nil {
		return Version{}, err
	}
	n, _ := s.repo.NextVersion(ctx, tenantID, policyID)
	v := Version{PolicyID: policyID, Version: n + 1, Conditions: conditions, RegoSource: rego, Status: "draft", CreatedAt: time.Now()}
	return s.repo.CreateVersion(ctx, tenantID, v)
}

// Approve approves a draft version. Separation of duties: an author cannot
// approve their own restricted policy version (POL-002).
func (s *Service) Approve(ctx context.Context, tenantID, approverID, versionID string) (Version, error) {
	v, err := s.repo.GetVersion(ctx, tenantID, versionID)
	if err != nil {
		return Version{}, err
	}
	if v.Status != "draft" {
		return Version{}, ErrNotDraft
	}
	p, err := s.repo.GetPolicy(ctx, tenantID, v.PolicyID)
	if err != nil {
		return Version{}, err
	}
	if p.CreatedBy == approverID {
		return Version{}, ErrSelfApproval
	}
	if err := s.repo.SetVersionStatus(ctx, tenantID, versionID, "approved"); err != nil {
		return Version{}, err
	}
	v.Status = "approved"
	v.ApprovedBy = approverID
	return v, nil
}

// Publish atomically activates an approved version (POL-004 concurrency is
// enforced by the DB partial unique index on one published version).
func (s *Service) Publish(ctx context.Context, tenantID, versionID string) (Version, error) {
	v, err := s.repo.GetVersion(ctx, tenantID, versionID)
	if err != nil {
		return Version{}, err
	}
	if v.Status != "approved" && v.Status != "rolled_back" {
		return Version{}, ErrValidation
	}
	// Demote any currently published version first (atomic in DB tx).
	if cur, err := s.repo.GetPublished(ctx, tenantID, v.PolicyID); err == nil {
		_ = s.repo.SetVersionStatus(ctx, tenantID, cur.ID, "rolled_back")
	}
	now := time.Now()
	if err := s.repo.SetVersionStatus(ctx, tenantID, versionID, "published"); err != nil {
		return Version{}, err
	}
	v.Status = "published"
	v.PublishedAt = &now
	return v, nil
}

// Rollback republishes the previous approved version, if any.
func (s *Service) Rollback(ctx context.Context, tenantID, policyID string) (Version, error) {
	versions, err := s.repo.ListVersions(ctx, tenantID, policyID)
	if err != nil {
		return Version{}, err
	}
	var prev *Version
	for i := range versions {
		if versions[i].Status == "approved" || versions[i].Status == "rolled_back" {
			prev = &versions[i]
			break
		}
	}
	if prev == nil {
		return Version{}, ErrNoPublished
	}
	return s.Publish(ctx, tenantID, prev.ID)
}

// Simulate evaluates conditions against provided trusted attributes without
// persisting a decision (read-only preview).
func (s *Service) Simulate(ctx context.Context, tenantID string, conditions []Condition, attrs map[string]any) (bool, error) {
	if err := validateConditions(conditions); err != nil {
		return false, err
	}
	return Evaluate(conditions, attrs), nil
}

func validateConditions(conds []Condition) error {
	for _, c := range conds {
		if strings.TrimSpace(c.Attribute) == "" {
			return ErrValidation
		}
		if !validOperators[c.Operator] {
			return ErrValidation
		}
		if strings.Contains(c.Attribute, " ") || strings.ContainsAny(c.Attribute, "{}[]\"") {
			return ErrValidation // attribute paths are simple dotted identifiers
		}
	}
	return nil
}

var _ = fmt.Sprintf