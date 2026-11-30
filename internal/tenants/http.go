package tenants

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/g-zenr/SSO/internal/platform/apperr"
	"github.com/g-zenr/SSO/internal/platform/httpx"
)

// Handler exposes tenant endpoints. Authorization is enforced by the middleware
// chain (caller identity + platform-admin check for mutations).
type Handler struct {
	svc *Service
}

// NewHandler builds a tenant HTTP handler.
func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

// Routes mounts tenant routes under the given router.
func (h *Handler) Routes(r chi.Router) {
	r.Post("/tenants", h.create)
	r.Get("/tenants/{id}", h.get)
}

type createReq struct {
	Slug string `json:"slug"`
	Name string `json:"name"`
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	var req createReq
	if err := decode(r, &req); err != nil {
		httpx.WriteError(w, apperr.Validation("invalid body"))
		return
	}
	t, err := h.svc.Create(r.Context(), req.Slug, req.Name)
	if err != nil {
		httpx.WriteError(w, apperr.Validation(err.Error()))
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, t)
}

func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	// Caller identity is set by trusted auth middleware (never client body).
	profileID := r.Header.Get("X-Profile-Id")
	if profileID == "" {
		httpx.WriteError(w, apperr.Unauthorized("authentication required"))
		return
	}
	t, err := h.svc.Get(r.Context(), id, profileID)
	if err != nil {
		httpx.WriteError(w, apperr.NotFound("tenant not found"))
		return
	}
	httpx.WriteJSON(w, http.StatusOK, t)
}