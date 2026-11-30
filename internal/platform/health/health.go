// Package health provides liveness and readiness handlers.
package health

import (
	"context"
	"net/http"

	"github.com/g-zenr/SSO/internal/platform/httpx"
)

// Checker reports readiness of a dependency.
type Checker struct {
	Name string
	Fn   func(ctx context.Context) error
}

// Handler serves /healthz (liveness) and /readyz (readiness).
type Handler struct {
	checkers []Checker
}

func New(checkers ...Checker) *Handler { return &Handler{checkers: checkers} }

func (h *Handler) Live(w http.ResponseWriter, r *http.Request) {
	httpx.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *Handler) Ready(w http.ResponseWriter, r *http.Request) {
	for _, c := range h.checkers {
		if err := c.Fn(r.Context()); err != nil {
			httpx.WriteJSON(w, http.StatusServiceUnavailable, map[string]string{
				"status":     "unavailable",
				"dependency": c.Name,
			})
			return
		}
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]string{"status": "ready"})
}