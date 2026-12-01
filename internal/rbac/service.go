// Package rbac implements role-based access control: permission catalog, roles
// (system + custom), role-permission associations, scoped role assignments, and
// direct grants with expiry. It prevents self-escalation and cross-tenant grants.
package rbac

import (
	"context"
	"errors"
	"strings"
	"time"
)

var (
	ErrNotFound     = errors.New("rbac: not found")
	ErrConflict     = errors.New("rbac: already exists")
	ErrValidation   = errors.New("rbac: invalid input")
	ErrSelfEscalate = errors.New("rbac: self-escalation denied")
)

// Valid scopes (RBAC scope dimension).
const (
	ScopeSelf         = "SELF"
	ScopeAssigned     = "ASSIGNED"
	ScopeTeam         = "TEAM"
	ScopeDepartment   = "DEPARTMENT"
	ScopeBranch       = "BRANCH"
	ScopeOrganization = "ORGANIZATION"
	ScopeTenant       = "TENANT"
	ScopeResource     = "RESOURCE"
	ScopePlatform     = "PLATFORM"
)

func validScope(s string) bool {
	switch s {
	case ScopeSelf, ScopeAssigned, ScopeTeam, ScopeDepartment, ScopeBranch,
		ScopeOrganization, ScopeTenant, ScopeResource, ScopePlatform:
		return true
	}
	return false
}

// Permission is a catalog entry.
type Permission struct {
	ID          string
	Key         string
	Module      string
	Resource    string
	Action      string
	Description string
	IsGuardrail bool
}

// Role is a system (TenantID=="") or custom role.
type Role struct {
	ID       string `json:"id"`
	TenantID string `json:"tenant_id"`
	Key      string `json:"key"`
	Name     string `json:"name"`
	IsSystem bool   `json:"is_system"`
}

// RoleAssignment binds a role to a profile at a scope.
type RoleAssignment struct {
	ID        string
	TenantID  string
	RoleID    string
	ProfileID string
	Scope     string
	ScopeRef  string
	GrantedBy string
	CreatedAt time.Time
}

// Grant is a direct permission grant with optional expiry.
type Grant struct {
	ID           string
	TenantID     string
	PermissionID string
	ProfileID    string
	Effect       string
	Scope        string
	ScopeRef     string
	ExpiresAt    *time.Time
	GrantedBy    string
	CreatedAt    time.Time
}

// Repository persists RBAC data within a tenant context (RLS enforced).
type Repository interface {
	UpsertPermission(ctx context.Context, p Permission) (Permission, error)
	ListPermissions(ctx context.Context) ([]Permission, error)
	CreateRole(ctx context.Context, r Role) (Role, error)
	GetRole(ctx context.Context, tenantID, id string) (Role, error)
	ListRoles(ctx context.Context, tenantID string) ([]Role, error)
	SetRolePermission(ctx context.Context, tenantID, roleID, permissionID, effect string) error
	ListRolePermissions(ctx context.Context, tenantID, roleID string) ([]Permission, error)
	CreateAssignment(ctx context.Context, a RoleAssignment) (RoleAssignment, error)
	ListAssignments(ctx context.Context, tenantID, profileID string) ([]RoleAssignment, error)
	CreateGrant(ctx context.Context, g Grant) (Grant, error)
	ListGrants(ctx context.Context, tenantID, profileID string) ([]Grant, error)
}

// Service coordinates RBAC operations.
type Service struct {
	repo Repository
}

// NewService builds an RBAC service.
func NewService(repo Repository) *Service { return &Service{repo: repo} }

// CreateRoleInput is validated role creation input.
type CreateRoleInput struct {
	Key       string
	Name      string
	Perms     []string // permission keys
}

// CreateRole creates a custom (non-system) role. Callers cannot create system
// roles or grant guardrail permissions (RBAC-002/003).
func (s *Service) CreateRole(ctx context.Context, tenantID string, in CreateRoleInput) (Role, error) {
	if tenantID == "" || strings.TrimSpace(in.Key) == "" || strings.TrimSpace(in.Name) == "" {
		return Role{}, ErrValidation
	}
	r := Role{TenantID: tenantID, Key: in.Key, Name: in.Name, IsSystem: false}
	created, err := s.repo.CreateRole(ctx, r)
	if err != nil {
		return Role{}, err
	}
	for _, key := range in.Perms {
		perms, err := s.repo.ListPermissions(ctx)
		if err != nil {
			return Role{}, err
		}
		var found *Permission
		for i := range perms {
			if perms[i].Key == key {
				found = &perms[i]
				break
			}
		}
		if found == nil {
			return Role{}, ErrValidation
		}
		if found.IsGuardrail {
			return Role{}, ErrValidation // cannot grant guardrail perms via custom role
		}
		if err := s.repo.SetRolePermission(ctx, tenantID, created.ID, found.ID, "allow"); err != nil {
			return Role{}, err
		}
	}
	return created, nil
}

// AssignRoleInput is validated assignment input.
type AssignRoleInput struct {
	RoleID    string
	ProfileID string
	Scope     string
	ScopeRef  string
}

// AssignRole assigns a role to a profile. It prevents self-escalation: a caller
// cannot grant a role to themselves that they do not already hold (RBAC-002).
func (s *Service) AssignRole(ctx context.Context, tenantID, callerProfileID string, in AssignRoleInput) (RoleAssignment, error) {
	if tenantID == "" || in.RoleID == "" || in.ProfileID == "" || !validScope(in.Scope) {
		return RoleAssignment{}, ErrValidation
	}
	if in.Scope == ScopePlatform && callerProfileID == in.ProfileID {
		return RoleAssignment{}, ErrSelfEscalate
	}
	// Self-escalation guard: cannot assign any role to yourself.
	if callerProfileID == in.ProfileID {
		return RoleAssignment{}, ErrSelfEscalate
	}
	a := RoleAssignment{
		TenantID: tenantID, RoleID: in.RoleID, ProfileID: in.ProfileID,
		Scope: in.Scope, ScopeRef: in.ScopeRef, GrantedBy: callerProfileID, CreatedAt: time.Now(),
	}
	return s.repo.CreateAssignment(ctx, a)
}

// GrantInput is validated direct-grant input.
type GrantInput struct {
	PermissionKey string
	ProfileID     string
	Effect        string
	Scope         string
	ScopeRef      string
	ExpiresAt     *time.Time
}

// CreateGrant creates a direct grant. Deny grants and expiry are supported; a
// caller cannot grant a permission to themselves (self-escalation).
func (s *Service) CreateGrant(ctx context.Context, tenantID, callerProfileID string, in GrantInput) (Grant, error) {
	if tenantID == "" || in.PermissionKey == "" || in.ProfileID == "" || !validScope(in.Scope) {
		return Grant{}, ErrValidation
	}
	if in.Effect != "allow" && in.Effect != "deny" {
		return Grant{}, ErrValidation
	}
	if callerProfileID == in.ProfileID {
		return Grant{}, ErrSelfEscalate
	}
	perms, err := s.repo.ListPermissions(ctx)
	if err != nil {
		return Grant{}, err
	}
	var perm *Permission
	for i := range perms {
		if perms[i].Key == in.PermissionKey {
			perm = &perms[i]
			break
		}
	}
	if perm == nil {
		return Grant{}, ErrValidation
	}
	g := Grant{
		TenantID: tenantID, PermissionID: perm.ID, ProfileID: in.ProfileID,
		Effect: in.Effect, Scope: in.Scope, ScopeRef: in.ScopeRef,
		ExpiresAt: in.ExpiresAt, GrantedBy: callerProfileID, CreatedAt: time.Now(),
	}
	return s.repo.CreateGrant(ctx, g)
}

// ListGrants returns grants for a profile, filtering expired ones unless includeExpired.
func (s *Service) ListGrants(ctx context.Context, tenantID, profileID string, includeExpired bool, now time.Time) ([]Grant, error) {
	grants, err := s.repo.ListGrants(ctx, tenantID, profileID)
	if err != nil {
		return nil, err
	}
	if includeExpired {
		return grants, nil
	}
	var out []Grant
	for _, g := range grants {
		if g.ExpiresAt != nil && now.After(*g.ExpiresAt) {
			continue // RBAC-004: expired grants excluded
		}
		out = append(out, g)
	}
	return out, nil
}