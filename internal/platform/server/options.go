package server

import authz "github.com/g-zenr/SSO/internal/authorization"

// options carries optional dependencies for the router.
type options struct {
	authz *authz.Handler
}

// Option configures optional router dependencies.
type Option func(*options)

// WithAuthorization registers the authorization decision endpoint.
func WithAuthorization(h *authz.Handler) Option {
	return func(o *options) { o.authz = h }
}