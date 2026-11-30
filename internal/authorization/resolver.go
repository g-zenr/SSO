package authz

import (
	"context"
)

// PrincipalResolver resolves trusted authorization inputs from the database:
// active roles, direct grants (with expiry), group-derived attributes, and
// resource ownership. It NEVER trusts client-supplied roles/attributes.
type PrincipalResolver interface {
	// Resolve gathers trusted grants and attributes for a subject in a tenant.
	Resolve(ctx context.Context, tenantID, subjectID, resourceType, resourceID string) (ResolvedPrincipal, error)
}

// ResolvedPrincipal is the trusted result of resolution.
type ResolvedPrincipal struct {
	Grants     []ResolvedGrant
	Attributes map[string]any
	Relationships map[string]any
}

// ResolvedGrant is a DB-backed grant after expiry filtering.
type ResolvedGrant struct {
	PermissionKey string
	Effect        string
	Scope         string
	ScopeRef      string
}

// ResolvingEngine wraps an Engine with a PrincipalResolver so that requests
// carry only trusted, DB-resolved attributes (ABAC-003 spoofing defense).
type ResolvingEngine struct {
	base      Engine
	resolver  PrincipalResolver
}

// NewResolvingEngine composes a base engine with a resolver.
func NewResolvingEngine(base Engine, resolver PrincipalResolver) *ResolvingEngine {
	return &ResolvingEngine{base: base, resolver: resolver}
}

// Evaluate resolves trusted inputs then delegates to the base engine. The
// caller-supplied Request.Attributes are IGNORED for security-sensitive keys;
// only resolver-provided attributes are used (spoofed attributes cannot grant).
func (e *ResolvingEngine) Evaluate(ctx context.Context, req Request) (Decision, error) {
	resolved, err := e.resolver.Resolve(ctx, req.TenantID, req.SubjectID, req.Resource, req.ResourceID)
	if err != nil {
		// Fail closed: resolution failure denies (RES-001).
		return deny("resolution_error"), nil
	}
	// Build a sanitized request: trusted attributes + relationships + grants.
	safe := req
	safe.Attributes = resolved.Attributes
	safe.Relationships = resolved.Relationships
	grants := make([]any, len(resolved.Grants))
	for i, g := range resolved.Grants {
		grants[i] = map[string]any{
			"permission_key": g.PermissionKey,
			"effect":         g.Effect,
			"scope":          g.Scope,
			"scope_ref":      g.ScopeRef,
		}
	}
	if safe.Attributes == nil {
		safe.Attributes = map[string]any{}
	}
	safe.Attributes["grants"] = grants
	return e.base.Evaluate(ctx, safe)
}

var _ Engine = (*ResolvingEngine)(nil)