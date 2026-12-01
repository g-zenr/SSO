// Package server wires the HTTP router, middleware and graceful shutdown.
package server

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/g-zenr/SSO/internal/platform/config"
	"github.com/g-zenr/SSO/internal/platform/health"
	"github.com/g-zenr/SSO/internal/platform/httpx"
	"github.com/g-zenr/SSO/internal/platform/logging"
)

// New builds the application router with the standard middleware stack.
func New(cfg config.Config, h *health.Handler, opts ...Option) http.Handler {
	r := chi.NewRouter()
	r.Use(httpx.CorrelationID)
	r.Use(httpx.Recover)
	r.Use(httpx.SecureHeaders)
	r.Use(httpx.MaxBytes(1 << 20))
	r.Use(httpx.Timeout(30 * time.Second))
	r.Use(httpx.CORS(cfg.AllowedOrigins))

	r.Get("/healthz", h.Live)
	r.Get("/readyz", h.Ready)

	var o options
	for _, fn := range opts {
		fn(&o)
	}

	r.Route("/api/v1", func(r chi.Router) {
		r.Get("/ping", func(w http.ResponseWriter, req *http.Request) {
			httpx.WriteJSON(w, http.StatusOK, map[string]string{
				"status":       "ok",
				"request_id":   httpx.CorrelationFromContext(req.Context()),
				"service":      "sso-api",
			})
		})
		if o.authz != nil {
			r.Post("/authorize", o.authz.Authorize)
			r.Post("/authorize/batch", o.authz.AuthorizeBatch)
		}
		if o.tenants != nil {
			o.tenants.Routes(r)
		}
		if o.applications != nil {
			o.applications.Routes(r)
		}
		if o.rbac != nil {
			o.rbac.Routes(r)
		}
		if o.orgs != nil {
			o.orgs.Routes(r)
		}
		if o.policy != nil {
			o.policy.Routes(r)
		}
		if o.audit != nil {
			o.audit.Routes(r)
		}
		if o.governance != nil {
			o.governance.Routes(r)
		}
		if o.sessions != nil {
			o.sessions.Routes(r)
		}
	})
	return r
}

// Run starts the server and blocks until ctx is cancelled, then shuts down gracefully.
func Run(ctx context.Context, addr string, handler http.Handler) error {
	srv := &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
	}
	errCh := make(chan error, 1)
	go func() {
		logging.FromContext(ctx).Info("http server listening", slog.String("addr", addr))
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()
	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		return srv.Shutdown(shutdownCtx)
	}
}