// Package applications manages the application registry: registration, scopes,
// redirect allowlists, suspension, owners, and restricted service identities.
// Provider OAuth client provisioning is operator-assisted; provider_client_id
// reconciles a local record with a real provider client (APP-01).
package applications

import (
	"context"
	"errors"
	"strings"
	"time"
)

var (
	// ErrNotFound indicates a missing application.
	ErrNotFound = errors.New("applications: not found")
	// ErrConflict indicates a uniqueness violation.
	ErrConflict = errors.New("applications: already exists")
	// ErrValidation indicates invalid input.
	ErrValidation = errors.New("applications: invalid input")
)

// Application is a registered application.
type Application struct {
	ID               string    `json:"id"`
	TenantID         string    `json:"tenant_id"`
	Slug             string    `json:"slug"`
	Name             string    `json:"name"`
	Description      string    `json:"description"`
	ProviderClientID string    `json:"provider_client_id"`
	ClientType       string    `json:"client_type"`
	RedirectURIs     []string  `json:"redirect_uris"`
	Scopes           []string  `json:"scopes"`
	Status           string    `json:"status"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

// ServicePrincipal is a restricted machine identity with a hashed secret.
type ServicePrincipal struct {
	ID           string
	TenantID     string
	ApplicationID string
	Name         string
	SecretHash   string
	SecretPrefix string
	ExpiresAt    *time.Time
	RevokedAt    *time.Time
	CreatedAt    time.Time
}

// Repository persists applications and service principals within a tenant
// context. Implementations MUST set the transaction-local tenant GUC so RLS
// enforces isolation.
type Repository interface {
	Create(ctx context.Context, a Application) (Application, error)
	Get(ctx context.Context, tenantID, id string) (Application, error)
	List(ctx context.Context, tenantID string, limit, offset int) ([]Application, int, error)
	Update(ctx context.Context, a Application) (Application, error)
	SetStatus(ctx context.Context, tenantID, id, status string) error
	CreateServicePrincipal(ctx context.Context, sp ServicePrincipal) (ServicePrincipal, error)
	ListServicePrincipals(ctx context.Context, tenantID, applicationID string) ([]ServicePrincipal, error)
	RevokeServicePrincipal(ctx context.Context, tenantID, id string) error
}

// Service coordinates application operations.
type Service struct {
	repo Repository
}

// NewService builds an application service.
func NewService(repo Repository) *Service { return &Service{repo: repo} }

// CreateInput is the validated creation input.
type CreateInput struct {
	Slug         string
	Name         string
	Description  string
	ClientType   string
	RedirectURIs []string
	Scopes       []string
}

// Create registers an application. Redirect URIs are validated for exact,
// absolute HTTPS (or localhost) form (SSO-002).
func (s *Service) Create(ctx context.Context, tenantID string, in CreateInput) (Application, error) {
	if tenantID == "" {
		return Application{}, ErrValidation
	}
	if strings.TrimSpace(in.Slug) == "" || strings.TrimSpace(in.Name) == "" {
		return Application{}, ErrValidation
	}
	if in.ClientType == "" {
		in.ClientType = "web"
	}
	switch in.ClientType {
	case "web", "spa", "native", "service":
	default:
		return Application{}, ErrValidation
	}
	for _, u := range in.RedirectURIs {
		if err := validateRedirectURI(u); err != nil {
			return Application{}, err
		}
	}
	a := Application{
		TenantID: tenantID, Slug: in.Slug, Name: in.Name, Description: in.Description,
		ClientType: in.ClientType, RedirectURIs: in.RedirectURIs, Scopes: in.Scopes, Status: "active",
	}
	return s.repo.Create(ctx, a)
}

// Get returns an application scoped to the tenant.
func (s *Service) Get(ctx context.Context, tenantID, id string) (Application, error) {
	return s.repo.Get(ctx, tenantID, id)
}

// List returns a paginated application list.
func (s *Service) List(ctx context.Context, tenantID string, limit, offset int) ([]Application, int, error) {
	if limit <= 0 || limit > 100 {
		limit = 25
	}
	if offset < 0 {
		offset = 0
	}
	return s.repo.List(ctx, tenantID, limit, offset)
}

// Update mutates mutable fields.
func (s *Service) Update(ctx context.Context, tenantID, id string, name, description string, redirectURIs, scopes []string) (Application, error) {
	for _, u := range redirectURIs {
		if err := validateRedirectURI(u); err != nil {
			return Application{}, err
		}
	}
	a, err := s.repo.Get(ctx, tenantID, id)
	if err != nil {
		return Application{}, err
	}
	if name != "" {
		a.Name = name
	}
	a.Description = description
	a.RedirectURIs = redirectURIs
	a.Scopes = scopes
	return s.repo.Update(ctx, a)
}

// Suspend disables an application (APP-01).
func (s *Service) Suspend(ctx context.Context, tenantID, id string) error {
	return s.repo.SetStatus(ctx, tenantID, id, "suspended")
}

// validateRedirectURI enforces exact absolute URIs; rejects wildcards/fragments.
func validateRedirectURI(raw string) error {
	u := strings.TrimSpace(raw)
	if u == "" {
		return ErrValidation
	}
	if strings.Contains(u, "*") {
		return ErrValidation // no wildcards (SSO-002)
	}
	lower := strings.ToLower(u)
	isLocalhost := strings.HasPrefix(lower, "http://localhost") || strings.HasPrefix(lower, "http://127.0.0.1")
	if !strings.HasPrefix(lower, "https://") && !isLocalhost {
		return ErrValidation
	}
	if strings.Contains(u, "#") {
		return ErrValidation
	}
	return nil
}