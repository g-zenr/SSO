package governance

import (
	"encoding/json"
	"io"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/g-zenr/SSO/internal/platform/apperr"
	"github.com/g-zenr/SSO/internal/platform/httpx"
)

// Handler exposes governance endpoints.
type Handler struct{ svc *Service }

// NewHandler builds a governance HTTP handler.
func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

// Routes mounts governance routes.
func (h *Handler) Routes(r chi.Router) {
	r.Post("/access-requests", h.create)
	r.Get("/access-requests", h.list)
	r.Post("/access-requests/{id}/approve", h.approve)
	r.Post("/access-requests/{id}/reject", h.reject)
}

func tenant(r *http.Request) string { return r.Header.Get("X-Tenant-Id") }
func caller(r *http.Request) string { return r.Header.Get("X-Profile-Id") }

func decode(r *http.Request, v any) error {
	defer r.Body.Close()
	return json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(v)
}

func ctxReq(w http.ResponseWriter, r *http.Request) (string, string, bool) {
	t, c := tenant(r), caller(r)
	if t == "" || c == "" {
		httpx.WriteError(w, apperr.Unauthorized("tenant and caller required"))
		return "", "", false
	}
	return t, c, true
}

type createReq struct {
	RoleID    string `json:"role_id"`
	Reason    string `json:"reason"`
	TTLSeconds int   `json:"ttl_seconds"`
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	t, c, ok := ctxReq(w, r)
	if !ok {
		return
	}
	var req createReq
	if decode(r, &req) != nil {
		httpx.WriteError(w, apperr.Validation("invalid body"))
		return
	}
	ttl := time.Duration(req.TTLSeconds) * time.Second
	ar, err := h.svc.Create(r.Context(), t, c, CreateInput{RoleID: req.RoleID, Reason: req.Reason, TTL: ttl})
	if err != nil {
		writeErr(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, ar)
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	t := tenant(r)
	if t == "" {
		httpx.WriteError(w, apperr.Unauthorized("tenant required"))
		return
	}
	out, _ := h.svc.List(r.Context(), t, r.URL.Query().Get("status"))
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"items": out})
}

func (h *Handler) approve(w http.ResponseWriter, r *http.Request) {
	t, c, ok := ctxReq(w, r)
	if !ok {
		return
	}
	ar, err := h.svc.Approve(r.Context(), t, c, chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, ar)
}

func (h *Handler) reject(w http.ResponseWriter, r *http.Request) {
	t, c, ok := ctxReq(w, r)
	if !ok {
		return
	}
	ar, err := h.svc.Reject(r.Context(), t, c, chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, ar)
}

func writeErr(w http.ResponseWriter, err error) {
	switch err {
	case ErrNotFound:
		httpx.WriteError(w, apperr.NotFound("not found"))
	case ErrSelfApproval:
		httpx.WriteError(w, apperr.Forbidden("self-approval denied"))
	case ErrValidation:
		httpx.WriteError(w, apperr.Validation("invalid input"))
	case ErrConflict:
		httpx.WriteError(w, apperr.Conflict("invalid state transition"))
	default:
		httpx.WriteError(w, apperr.Internal("request failed"))
	}
}