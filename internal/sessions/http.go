package sessions

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/g-zenr/SSO/internal/platform/apperr"
	"github.com/g-zenr/SSO/internal/platform/httpx"
)

// Handler exposes session endpoints.
type Handler struct{ svc *Service }

// NewHandler builds a session HTTP handler.
func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

// Routes mounts session routes.
func (h *Handler) Routes(r chi.Router) {
	r.Get("/sessions", h.list)
	r.Post("/sessions/{id}/revoke", h.revoke)
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	t := r.Header.Get("X-Tenant-Id")
	if t == "" {
		httpx.WriteError(w, apperr.Unauthorized("tenant required"))
		return
	}
	subject := r.URL.Query().Get("subject_id")
	out, _ := h.svc.List(r.Context(), t, subject)
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"items": out})
}

func (h *Handler) revoke(w http.ResponseWriter, r *http.Request) {
	t := r.Header.Get("X-Tenant-Id")
	if t == "" {
		httpx.WriteError(w, apperr.Unauthorized("tenant required"))
		return
	}
	if err := h.svc.Revoke(r.Context(), t, chi.URLParam(r, "id")); err != nil {
		httpx.WriteError(w, apperr.NotFound("session not found"))
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]string{"status": "revoked"})
}