package applications

import (
	"encoding/json"
	"io"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/g-zenr/SSO/internal/platform/apperr"
	"github.com/g-zenr/SSO/internal/platform/httpx"
)

// Handler exposes application registry endpoints. Tenant scope is derived from
// the trusted auth context (X-Tenant-Id set by middleware), never the body.
type Handler struct {
	svc *Service
}

// NewHandler builds an application HTTP handler.
func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

// Routes mounts application routes.
func (h *Handler) Routes(r chi.Router) {
	r.Post("/applications", h.create)
	r.Get("/applications", h.list)
	r.Get("/applications/{id}", h.get)
	r.Patch("/applications/{id}", h.update)
	r.Post("/applications/{id}/suspend", h.suspend)
	r.Post("/applications/{id}/service-principals", h.createSP)
	r.Get("/applications/{id}/service-principals", h.listSP)
	r.Post("/service-principals/{spId}/revoke", h.revokeSP)
}

func tenantFrom(r *http.Request) string { return r.Header.Get("X-Tenant-Id") }

func decode(r *http.Request, v any) error {
	defer r.Body.Close()
	return json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(v)
}

type createReq struct {
	Slug         string   `json:"slug"`
	Name         string   `json:"name"`
	Description  string   `json:"description"`
	ClientType   string   `json:"client_type"`
	RedirectURIs []string `json:"redirect_uris"`
	Scopes       []string `json:"scopes"`
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	tenant := tenantFrom(r)
	if tenant == "" {
		httpx.WriteError(w, apperr.Unauthorized("tenant context required"))
		return
	}
	var req createReq
	if err := decode(r, &req); err != nil {
		httpx.WriteError(w, apperr.Validation("invalid body"))
		return
	}
	a, err := h.svc.Create(r.Context(), tenant, CreateInput{
		Slug: req.Slug, Name: req.Name, Description: req.Description,
		ClientType: req.ClientType, RedirectURIs: req.RedirectURIs, Scopes: req.Scopes,
	})
	if err != nil {
		writeAppErr(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, a)
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	tenant := tenantFrom(r)
	if tenant == "" {
		httpx.WriteError(w, apperr.Unauthorized("tenant context required"))
		return
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	apps, total, err := h.svc.List(r.Context(), tenant, limit, offset)
	if err != nil {
		httpx.WriteError(w, apperr.Internal("list failed"))
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"items": apps, "total": total})
}

func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	tenant := tenantFrom(r)
	if tenant == "" {
		httpx.WriteError(w, apperr.Unauthorized("tenant context required"))
		return
	}
	a, err := h.svc.Get(r.Context(), tenant, chi.URLParam(r, "id"))
	if err != nil {
		writeAppErr(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, a)
}

type updateReq struct {
	Name         string   `json:"name"`
	Description  string   `json:"description"`
	RedirectURIs []string `json:"redirect_uris"`
	Scopes       []string `json:"scopes"`
}

func (h *Handler) update(w http.ResponseWriter, r *http.Request) {
	tenant := tenantFrom(r)
	if tenant == "" {
		httpx.WriteError(w, apperr.Unauthorized("tenant context required"))
		return
	}
	var req updateReq
	if err := decode(r, &req); err != nil {
		httpx.WriteError(w, apperr.Validation("invalid body"))
		return
	}
	a, err := h.svc.Update(r.Context(), tenant, chi.URLParam(r, "id"), req.Name, req.Description, req.RedirectURIs, req.Scopes)
	if err != nil {
		writeAppErr(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, a)
}

func (h *Handler) suspend(w http.ResponseWriter, r *http.Request) {
	tenant := tenantFrom(r)
	if tenant == "" {
		httpx.WriteError(w, apperr.Unauthorized("tenant context required"))
		return
	}
	if err := h.svc.Suspend(r.Context(), tenant, chi.URLParam(r, "id")); err != nil {
		writeAppErr(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]string{"status": "suspended"})
}

type spReq struct {
	Name     string `json:"name"`
	Scopes   string `json:"scopes"`
}

func (h *Handler) createSP(w http.ResponseWriter, r *http.Request) {
	tenant := tenantFrom(r)
	if tenant == "" {
		httpx.WriteError(w, apperr.Unauthorized("tenant context required"))
		return
	}
	var req spReq
	if err := decode(r, &req); err != nil || req.Name == "" {
		httpx.WriteError(w, apperr.Validation("name required"))
		return
	}
	plaintext, prefix, hash := GenerateSecret()
	sp, err := h.svc.repo.CreateServicePrincipal(r.Context(), ServicePrincipal{
		TenantID: tenant, ApplicationID: chi.URLParam(r, "id"), Name: req.Name,
		SecretHash: hash, SecretPrefix: prefix,
	})
	if err != nil {
		httpx.WriteError(w, apperr.Internal("create failed"))
		return
	}
	// Plaintext secret is returned exactly once; only the hash is stored.
	httpx.WriteJSON(w, http.StatusCreated, map[string]any{
		"service_principal": sp,
		"secret":            plaintext,
	})
}

func (h *Handler) listSP(w http.ResponseWriter, r *http.Request) {
	tenant := tenantFrom(r)
	if tenant == "" {
		httpx.WriteError(w, apperr.Unauthorized("tenant context required"))
		return
	}
	sps, err := h.svc.repo.ListServicePrincipals(r.Context(), tenant, chi.URLParam(r, "id"))
	if err != nil {
		httpx.WriteError(w, apperr.Internal("list failed"))
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"items": sps})
}

func (h *Handler) revokeSP(w http.ResponseWriter, r *http.Request) {
	tenant := tenantFrom(r)
	if tenant == "" {
		httpx.WriteError(w, apperr.Unauthorized("tenant context required"))
		return
	}
	if err := h.svc.repo.RevokeServicePrincipal(r.Context(), tenant, chi.URLParam(r, "spId")); err != nil {
		writeAppErr(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]string{"status": "revoked"})
}

func writeAppErr(w http.ResponseWriter, err error) {
	switch err {
	case ErrNotFound:
		httpx.WriteError(w, apperr.NotFound("application not found"))
	case ErrConflict:
		httpx.WriteError(w, apperr.Conflict("application already exists"))
	case ErrValidation:
		httpx.WriteError(w, apperr.Validation("invalid input"))
	default:
		httpx.WriteError(w, apperr.Internal("request failed"))
	}
}