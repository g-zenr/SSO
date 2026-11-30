package audit

import (
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/g-zenr/SSO/internal/platform/apperr"
	"github.com/g-zenr/SSO/internal/platform/httpx"
)

// Handler exposes audit endpoints.
type Handler struct{ svc *Service }

// NewHandler builds an audit HTTP handler.
func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

// Routes mounts audit routes.
func (h *Handler) Routes(r chi.Router) {
	r.Get("/audit/events", h.search)
}

func decode(r *http.Request, v any) error {
	defer r.Body.Close()
	return json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(v)
}

func (h *Handler) search(w http.ResponseWriter, r *http.Request) {
	t := r.Header.Get("X-Tenant-Id")
	if t == "" {
		httpx.WriteError(w, apperr.Unauthorized("tenant required"))
		return
	}
	q := r.URL.Query()
	limit, _ := strconv.Atoi(q.Get("limit"))
	offset, _ := strconv.Atoi(q.Get("offset"))
	f := SearchFilter{
		Action: q.Get("action"), Decision: q.Get("decision"),
		ActorID: q.Get("actor_id"), CorrelationID: q.Get("correlation_id"),
	}
	if from := q.Get("from"); from != "" {
		if ts, err := time.Parse(time.RFC3339, from); err == nil {
			f.From = &ts
		}
	}
	if to := q.Get("to"); to != "" {
		if ts, err := time.Parse(time.RFC3339, to); err == nil {
			f.To = &ts
		}
	}
	events, total, err := h.svc.Search(r.Context(), t, f, limit, offset)
	if err != nil {
		httpx.WriteError(w, apperr.Internal("search failed"))
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"items": events, "total": total})
}