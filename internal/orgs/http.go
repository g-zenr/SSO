package orgs

import (
	"encoding/json"
	"io"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/g-zenr/SSO/internal/platform/apperr"
	"github.com/g-zenr/SSO/internal/platform/httpx"
)

// Handler exposes org/department/group endpoints.
type Handler struct{ svc *Service }

// NewHandler builds an org HTTP handler.
func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

// Routes mounts org routes.
func (h *Handler) Routes(r chi.Router) {
	r.Post("/organizations", h.createOrg)
	r.Get("/organizations", h.listOrgs)
	r.Post("/departments", h.createDept)
	r.Get("/departments", h.listDepts)
	r.Post("/groups", h.createGroup)
	r.Get("/groups", h.listGroups)
	r.Post("/groups/{id}/members", h.addMember)
	r.Get("/groups/{id}/members", h.listMembers)
	r.Delete("/groups/{id}/members/{profileId}", h.removeMember)
}

func tenant(r *http.Request) string { return r.Header.Get("X-Tenant-Id") }

func decode(r *http.Request, v any) error {
	defer r.Body.Close()
	return json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(v)
}

func requireTenant(w http.ResponseWriter, r *http.Request) (string, bool) {
	t := tenant(r)
	if t == "" {
		httpx.WriteError(w, apperr.Unauthorized("tenant context required"))
		return "", false
	}
	return t, true
}

type orgReq struct {
	Name     string `json:"name"`
	ParentID string `json:"parent_id"`
}

func (h *Handler) createOrg(w http.ResponseWriter, r *http.Request) {
	t, ok := requireTenant(w, r)
	if !ok {
		return
	}
	var req orgReq
	if decode(r, &req) != nil {
		httpx.WriteError(w, apperr.Validation("invalid body"))
		return
	}
	o, err := h.svc.CreateOrg(r.Context(), t, req.Name, req.ParentID)
	if err != nil {
		writeErr(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, o)
}

func (h *Handler) listOrgs(w http.ResponseWriter, r *http.Request) {
	t, ok := requireTenant(w, r)
	if !ok {
		return
	}
	out, _ := h.svc.ListOrgs(r.Context(), t)
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"items": out})
}

type deptReq struct {
	Name string `json:"name"`
	OrgID string `json:"organization_id"`
}

func (h *Handler) createDept(w http.ResponseWriter, r *http.Request) {
	t, ok := requireTenant(w, r)
	if !ok {
		return
	}
	var req deptReq
	if decode(r, &req) != nil {
		httpx.WriteError(w, apperr.Validation("invalid body"))
		return
	}
	d, err := h.svc.CreateDepartment(r.Context(), t, req.OrgID, req.Name)
	if err != nil {
		writeErr(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, d)
}

func (h *Handler) listDepts(w http.ResponseWriter, r *http.Request) {
	t, ok := requireTenant(w, r)
	if !ok {
		return
	}
	out, _ := h.svc.ListDepartments(r.Context(), t)
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"items": out})
}

type groupReq struct{ Name string `json:"name"` }

func (h *Handler) createGroup(w http.ResponseWriter, r *http.Request) {
	t, ok := requireTenant(w, r)
	if !ok {
		return
	}
	var req groupReq
	if decode(r, &req) != nil {
		httpx.WriteError(w, apperr.Validation("invalid body"))
		return
	}
	g, err := h.svc.CreateGroup(r.Context(), t, req.Name)
	if err != nil {
		writeErr(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, g)
}

func (h *Handler) listGroups(w http.ResponseWriter, r *http.Request) {
	t, ok := requireTenant(w, r)
	if !ok {
		return
	}
	out, _ := h.svc.ListGroups(r.Context(), t)
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"items": out})
}

type memberReq struct{ ProfileID string `json:"profile_id"` }

func (h *Handler) addMember(w http.ResponseWriter, r *http.Request) {
	t, ok := requireTenant(w, r)
	if !ok {
		return
	}
	var req memberReq
	if decode(r, &req) != nil {
		httpx.WriteError(w, apperr.Validation("invalid body"))
		return
	}
	if err := h.svc.AddGroupMember(r.Context(), t, chi.URLParam(r, "id"), req.ProfileID); err != nil {
		writeErr(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]string{"status": "added"})
}

func (h *Handler) listMembers(w http.ResponseWriter, r *http.Request) {
	t, ok := requireTenant(w, r)
	if !ok {
		return
	}
	out, err := h.svc.ListGroupMembers(r.Context(), t, chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"items": out})
}

func (h *Handler) removeMember(w http.ResponseWriter, r *http.Request) {
	t, ok := requireTenant(w, r)
	if !ok {
		return
	}
	if err := h.svc.RemoveGroupMember(r.Context(), t, chi.URLParam(r, "id"), chi.URLParam(r, "profileId")); err != nil {
		writeErr(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]string{"status": "removed"})
}

func writeErr(w http.ResponseWriter, err error) {
	switch err {
	case ErrNotFound:
		httpx.WriteError(w, apperr.NotFound("not found"))
	case ErrConflict:
		httpx.WriteError(w, apperr.Conflict("already exists"))
	case ErrValidation:
		httpx.WriteError(w, apperr.Validation("invalid input"))
	default:
		httpx.WriteError(w, apperr.Internal("request failed"))
	}
}