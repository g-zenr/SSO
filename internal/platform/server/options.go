package server

import (
	authz "github.com/g-zenr/SSO/internal/authorization"
	"github.com/g-zenr/SSO/internal/applications"
	"github.com/g-zenr/SSO/internal/audit"
	"github.com/g-zenr/SSO/internal/governance"
	"github.com/g-zenr/SSO/internal/orgs"
	"github.com/g-zenr/SSO/internal/policy"
	"github.com/g-zenr/SSO/internal/rbac"
	"github.com/g-zenr/SSO/internal/sessions"
	"github.com/g-zenr/SSO/internal/tenants"
)

// options carries optional dependencies for the router.
type options struct {
	authz        *authz.Handler
	tenants      *tenants.Handler
	applications *applications.Handler
	rbac         *rbac.Handler
	orgs         *orgs.Handler
	policy       *policy.Handler
	audit        *audit.Handler
	governance   *governance.Handler
	sessions     *sessions.Handler
}

// Option configures optional router dependencies.
type Option func(*options)

// WithAuthorization registers the authorization decision endpoint.
func WithAuthorization(h *authz.Handler) Option { return func(o *options) { o.authz = h } }

// WithTenants registers tenant management endpoints.
func WithTenants(h *tenants.Handler) Option { return func(o *options) { o.tenants = h } }

// WithApplications registers application registry endpoints.
func WithApplications(h *applications.Handler) Option { return func(o *options) { o.applications = h } }

// WithRBAC registers RBAC endpoints.
func WithRBAC(h *rbac.Handler) Option { return func(o *options) { o.rbac = h } }

// WithOrgs registers organization/department/group endpoints.
func WithOrgs(h *orgs.Handler) Option { return func(o *options) { o.orgs = h } }

// WithPolicy registers Policy Studio endpoints.
func WithPolicy(h *policy.Handler) Option { return func(o *options) { o.policy = h } }

// WithAudit registers audit endpoints.
func WithAudit(h *audit.Handler) Option { return func(o *options) { o.audit = h } }

// WithGovernance registers governance endpoints.
func WithGovernance(h *governance.Handler) Option { return func(o *options) { o.governance = h } }

// WithSessions registers session endpoints.
func WithSessions(h *sessions.Handler) Option { return func(o *options) { o.sessions = h } }