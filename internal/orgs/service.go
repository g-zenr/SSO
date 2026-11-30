// Package orgs manages organizations, departments, and groups within a tenant,
// plus group membership. All operations are tenant-scoped and RLS-enforced.
package orgs

import (
	"context"
	"errors"
	"strings"
)

var (
	ErrNotFound   = errors.New("orgs: not found")
	ErrConflict   = errors.New("orgs: already exists")
	ErrValidation = errors.New("orgs: invalid input")
)

// Organization is a tenant-scoped org unit (may nest via parent).
type Organization struct {
	ID       string
	TenantID string
	Name     string
	ParentID string
}

// Department is a tenant-scoped department.
type Department struct {
	ID             string
	TenantID       string
	OrganizationID string
	Name           string
}

// Group is a tenant-scoped group.
type Group struct {
	ID       string
	TenantID string
	Name     string
}

// Repository persists org data within a tenant context (RLS enforced).
type Repository interface {
	CreateOrg(ctx context.Context, o Organization) (Organization, error)
	ListOrgs(ctx context.Context, tenantID string) ([]Organization, error)
	CreateDepartment(ctx context.Context, d Department) (Department, error)
	ListDepartments(ctx context.Context, tenantID string) ([]Department, error)
	CreateGroup(ctx context.Context, g Group) (Group, error)
	ListGroups(ctx context.Context, tenantID string) ([]Group, error)
	AddGroupMember(ctx context.Context, tenantID, groupID, profileID string) error
	ListGroupMembers(ctx context.Context, tenantID, groupID string) ([]string, error)
	RemoveGroupMember(ctx context.Context, tenantID, groupID, profileID string) error
}

// Service coordinates org operations.
type Service struct{ repo Repository }

// NewService builds an org service.
func NewService(repo Repository) *Service { return &Service{repo: repo} }

func (s *Service) CreateOrg(ctx context.Context, tenantID, name, parentID string) (Organization, error) {
	if tenantID == "" || strings.TrimSpace(name) == "" {
		return Organization{}, ErrValidation
	}
	return s.repo.CreateOrg(ctx, Organization{TenantID: tenantID, Name: name, ParentID: parentID})
}

func (s *Service) ListOrgs(ctx context.Context, tenantID string) ([]Organization, error) {
	return s.repo.ListOrgs(ctx, tenantID)
}

func (s *Service) CreateDepartment(ctx context.Context, tenantID, orgID, name string) (Department, error) {
	if tenantID == "" || strings.TrimSpace(name) == "" {
		return Department{}, ErrValidation
	}
	return s.repo.CreateDepartment(ctx, Department{TenantID: tenantID, OrganizationID: orgID, Name: name})
}

func (s *Service) ListDepartments(ctx context.Context, tenantID string) ([]Department, error) {
	return s.repo.ListDepartments(ctx, tenantID)
}

func (s *Service) CreateGroup(ctx context.Context, tenantID, name string) (Group, error) {
	if tenantID == "" || strings.TrimSpace(name) == "" {
		return Group{}, ErrValidation
	}
	return s.repo.CreateGroup(ctx, Group{TenantID: tenantID, Name: name})
}

func (s *Service) ListGroups(ctx context.Context, tenantID string) ([]Group, error) {
	return s.repo.ListGroups(ctx, tenantID)
}

func (s *Service) AddGroupMember(ctx context.Context, tenantID, groupID, profileID string) error {
	if tenantID == "" || groupID == "" || profileID == "" {
		return ErrValidation
	}
	return s.repo.AddGroupMember(ctx, tenantID, groupID, profileID)
}

func (s *Service) ListGroupMembers(ctx context.Context, tenantID, groupID string) ([]string, error) {
	return s.repo.ListGroupMembers(ctx, tenantID, groupID)
}

func (s *Service) RemoveGroupMember(ctx context.Context, tenantID, groupID, profileID string) error {
	return s.repo.RemoveGroupMember(ctx, tenantID, groupID, profileID)
}