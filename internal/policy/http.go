package policy

import (
	"encoding/json"
	"io"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/g-zenr/SSO/internal/platform/apperr"
	"github.com/g-zenr/SSO/internal/platform/httpx"
)

// Handler exposes Policy Studio endpoints.
type Handler struct{ svc *Service }

// NewHandler builds a policy HTTP handler.
func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

// Routes mounts policy routes.
func (h *Handler) Routes(r chi.Router) {
	r.Post("/policies", h.create)
	r.Get("/policies", h.list)
	r.Post("/policies/{id}/versions", h.addVersion)
	r.Post("/versions/{vid}/approve", h.approve)
	r.Post("/versions/{vid}/publish", h.publish)
	r.Post("/policies/{id}/rollback", h.rollback)
	r.Post("/policies/simulate", h.simulate)
}

func tenant(r *http.Request) string { return r.Header.Get("X-Tenant-Id") }
func caller(r *http.Request) string { return r.Header.Get("X-Profile-Id") }

func decode(r *http.Request, v any) error {
	defer r.Body.Close()
	return json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(v)
}

func reqCtx(w http.ResponseWriter, r *http.Request) (string, string, bool) {
	t, c := tenant(r), caller(r)
	if t == "" || c == "" {
		httpx.WriteError(w, apperr.Unauthorized("tenant and caller required"))
		return "", "", false
	}
	return t, c, true
}

type condJSON struct {
	Attribute string `json:"attribute"`
	Operator  string `json:"operator"`
	Value     any    `json:"value"`
}

func toConds(in []condJSON) []Condition {
	out := make([]Condition, len(in))
	for i, c := range in {
		out[i] = Condition{Attribute: c.Attribute, Operator: c.Operator, Value: c.Value}
	}
	return out
}

type createReq struct {
	Key         string     `json:"key"`
	Name        string     `json:"name"`
	Description string     `json:"description"`
	Conditions  []condJSON `json:"conditions"`
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	t, c, ok := reqCtx(w, r)
	if !ok {
		return
	}
	var req createReq
	if decode(r, &req) != nil {
		httpx.WriteError(w, apperr.Validation("invalid body"))
		return
	}
	p, v, err := h.svc.CreateDraft(r.Context(), t, c, CreateDraftInput{
		Key: req.Key, Name: req.Name, Description: req.Description, Conditions: toConds(req.Conditions),
	})
	if err != nil {
		writeErr(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, map[string]any{"policy": p, "version": v})
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	t := tenant(r)
	if t == "" {
		httpx.WriteError(w, apperr.Unauthorized("tenant required"))
		return
	}
	out, _ := h.svc.repo.ListPolicies(r.Context(), t)
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"items": out})
}

func (h *Handler) addVersion(w http.ResponseWriter, r *http.Request) {
	t, _, ok := reqCtx(w, r)
	if !ok {
		return
	}
	var req struct {
		Conditions []condJSON `json:"conditions"`
	}
	if decode(r, &req) != nil {
		httpx.WriteError(w, apperr.Validation("invalid body"))
		return
	}
	v, err := h.svc.AddVersion(r.Context(), t, chi.URLParam(r, "id"), toConds(req.Conditions))
	if err != nil {
		writeErr(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, v)
}

func (h *Handler) approve(w http.ResponseWriter, r *http.Request) {
	t, c, ok := reqCtx(w, r)
	if !ok {
		return
	}
	v, err := h.svc.Approve(r.Context(), t, c, chi.URLParam(r, "vid"))
	if err != nil {
		writeErr(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, v)
}

func (h *Handler) publish(w http.ResponseWriter, r *http.Request) {
	t, _, ok := reqCtx(w, r)
	if !ok {
		return
	}
	v, err := h.svc.Publish(r.Context(), t, chi.URLParam(r, "vid"))
	if err != nil {
		writeErr(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, v)
}

func (h *Handler) rollback(w http.ResponseWriter, r *http.Request) {
	t, _, ok := reqCtx(w, r)
	if !ok {
		return
	}
	v, err := h.svc.Rollback(r.Context(), t, chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, v)
}

func (h *Handler) simulate(w http.ResponseWriter, r *http.Request) {
	_, _, ok := reqCtx(w, r)
	if !ok {
		return
	}
	var req struct {
		Conditions []condJSON       `json:"conditions"`
		Attributes map[string]any   `json:"attributes"`
	}
	if decode(r, &req) != nil {
		httpx.WriteError(w, apperr.Validation("invalid body"))
		return
	}
	res, err := h.svc.Simulate(r.Context(), tenant(r), toConds(req.Conditions), req.Attributes)
	if err != nil {
		writeErr(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"result": res})
}

func writeErr(w http.ResponseWriter, err error) {
	switch err {
	case ErrNotFound:
		httpx.WriteError(w, apperr.NotFound("not found"))
	case ErrConflict:
		httpx.WriteError(w, apperr.Conflict("already exists"))
	case ErrSelfApproval:
		httpx.WriteError(w, apperr.Forbidden("self-approval denied"))
	case ErrValidation, ErrNotDraft:
		httpx.WriteError(w, apperr.Validation("invalid operation"))
	default:
		httpx.WriteError(w, apperr.Internal("request failed"))
	}
}