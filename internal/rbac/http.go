package rbac

import (
	"encoding/json"
	"io"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/g-zenr/SSO/internal/platform/apperr"
	"github.com/g-zenr/SSO/internal/platform/httpx"
)

// Handler exposes RBAC endpoints.
type Handler struct {
	svc *Service
}

// NewHandler builds an RBAC HTTP handler.
func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

// Routes mounts RBAC routes.
func (h *Handler) Routes(r chi.Router) {
	r.Get("/permissions", h.listPermissions)
	r.Post("/roles", h.createRole)
	r.Get("/roles", h.listRoles)
	r.Post("/roles/{id}/assign", h.assign)
	r.Post("/grants", h.createGrant)
	r.Get("/grants", h.listGrants)
}

func tenant(r *http.Request) string { return r.Header.Get("X-Tenant-Id") }
func caller(r *http.Request) string { return r.Header.Get("X-Profile-Id") }

func decode(r *http.Request, v any) error {
	defer r.Body.Close()
	return json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(v)
}

func (h *Handler) listPermissions(w http.ResponseWriter, r *http.Request) {
	perms, err := h.svc.repo.ListPermissions(r.Context())
	if err != nil {
		httpx.WriteError(w, apperr.Internal("list failed"))
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"items": perms})
}

type roleReq struct {
	Key   string   `json:"key"`
	Name  string   `json:"name"`
	Perms []string `json:"perms"`
}

func (h *Handler) createRole(w http.ResponseWriter, r *http.Request) {
	t := tenant(r)
	if t == "" || caller(r) == "" {
		httpx.WriteError(w, apperr.Unauthorized("tenant and caller required"))
		return
	}
	var req roleReq
	if err := decode(r, &req); err != nil {
		httpx.WriteError(w, apperr.Validation("invalid body"))
		return
	}
	role, err := h.svc.CreateRole(r.Context(), t, CreateRoleInput{Key: req.Key, Name: req.Name, Perms: req.Perms})
	if err != nil {
		writeErr(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, role)
}

func (h *Handler) listRoles(w http.ResponseWriter, r *http.Request) {
	t := tenant(r)
	if t == "" {
		httpx.WriteError(w, apperr.Unauthorized("tenant required"))
		return
	}
	roles, err := h.svc.repo.ListRoles(r.Context(), t)
	if err != nil {
		httpx.WriteError(w, apperr.Internal("list failed"))
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"items": roles})
}

type assignReq struct {
	ProfileID string `json:"profile_id"`
	Scope     string `json:"scope"`
	ScopeRef  string `json:"scope_ref"`
}

func (h *Handler) assign(w http.ResponseWriter, r *http.Request) {
	t := tenant(r)
	if t == "" || caller(r) == "" {
		httpx.WriteError(w, apperr.Unauthorized("tenant and caller required"))
		return
	}
	var req assignReq
	if err := decode(r, &req); err != nil {
		httpx.WriteError(w, apperr.Validation("invalid body"))
		return
	}
	a, err := h.svc.AssignRole(r.Context(), t, caller(r), AssignRoleInput{
		RoleID: chi.URLParam(r, "id"), ProfileID: req.ProfileID, Scope: req.Scope, ScopeRef: req.ScopeRef,
	})
	if err != nil {
		writeErr(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, a)
}

type grantReq struct {
	PermissionKey string  `json:"permission_key"`
	ProfileID     string  `json:"profile_id"`
	Effect        string  `json:"effect"`
	Scope         string  `json:"scope"`
	ScopeRef      string  `json:"scope_ref"`
	ExpiresAt     *string `json:"expires_at"`
}

func (h *Handler) createGrant(w http.ResponseWriter, r *http.Request) {
	t := tenant(r)
	if t == "" || caller(r) == "" {
		httpx.WriteError(w, apperr.Unauthorized("tenant and caller required"))
		return
	}
	var req grantReq
	if err := decode(r, &req); err != nil {
		httpx.WriteError(w, apperr.Validation("invalid body"))
		return
	}
	var exp *time.Time
	if req.ExpiresAt != nil && *req.ExpiresAt != "" {
		parsed, err := time.Parse(time.RFC3339, *req.ExpiresAt)
		if err != nil {
			httpx.WriteError(w, apperr.Validation("invalid expires_at"))
			return
		}
		exp = &parsed
	}
	g, err := h.svc.CreateGrant(r.Context(), t, caller(r), GrantInput{
		PermissionKey: req.PermissionKey, ProfileID: req.ProfileID, Effect: req.Effect,
		Scope: req.Scope, ScopeRef: req.ScopeRef, ExpiresAt: exp,
	})
	if err != nil {
		writeErr(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, g)
}

func (h *Handler) listGrants(w http.ResponseWriter, r *http.Request) {
	t := tenant(r)
	if t == "" {
		httpx.WriteError(w, apperr.Unauthorized("tenant required"))
		return
	}
	profileID := r.URL.Query().Get("profile_id")
	grants, err := h.svc.ListGrants(r.Context(), t, profileID, false, time.Now())
	if err != nil {
		httpx.WriteError(w, apperr.Internal("list failed"))
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"items": grants})
}

func writeErr(w http.ResponseWriter, err error) {
	switch err {
	case ErrNotFound:
		httpx.WriteError(w, apperr.NotFound("not found"))
	case ErrConflict:
		httpx.WriteError(w, apperr.Conflict("already exists"))
	case ErrSelfEscalate:
		httpx.WriteError(w, apperr.Forbidden("self-escalation denied"))
	case ErrValidation:
		httpx.WriteError(w, apperr.Validation("invalid input"))
	default:
		httpx.WriteError(w, apperr.Internal("request failed"))
	}
}