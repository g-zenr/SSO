// Command api is the SSO platform HTTP API entrypoint.
package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/g-zenr/SSO/internal/platform/config"
	"github.com/g-zenr/SSO/internal/platform/health"
	"github.com/g-zenr/SSO/internal/platform/logging"
	"github.com/g-zenr/SSO/internal/platform/server"
	authz "github.com/g-zenr/SSO/internal/authorization"
	"github.com/g-zenr/SSO/internal/applications"
	"github.com/g-zenr/SSO/internal/audit"
	"github.com/g-zenr/SSO/internal/governance"
	"github.com/g-zenr/SSO/internal/orgs"
	"github.com/g-zenr/SSO/internal/policy"
	"github.com/g-zenr/SSO/internal/rbac"
	"github.com/g-zenr/SSO/internal/sessions"
	"github.com/g-zenr/SSO/internal/tenants"
)

func main() {
	cfg, err := config.LoadFromEnv()
	if err != nil {
		// Fail safe: no fallback secrets, no secret values logged (ENV-001).
		slog.Error("configuration error", slog.String("error", err.Error()))
		os.Exit(1)
	}

	logger := logging.New(cfg.AppEnv == config.ModeDevelopment)
	slog.SetDefault(logger)
	logger.Info("starting sso-api", slog.Any("config", cfg.Redacted()))

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	h := health.New() // dependency checkers added as integrations land

	repos, err := buildRepositories(context.Background(), cfg, logger)
	if err != nil {
		// Fail safe: never fall back to memory on DB errors (P0).
		logger.Error("repository initialization failed; refusing to start", slog.String("error", err.Error()))
		os.Exit(1)
	}
	defer repos.close()

	h = health.New(health.Checker{Name: "database", Fn: repos.ready})

	authzEngine, err := authz.NewOPAEngine()
	if err != nil {
		logger.Error("authorization engine init failed", slog.String("error", err.Error()))
		os.Exit(1)
	}
	handler := server.New(cfg, h,
		server.WithAuthorization(authz.NewHandler(authzEngine)),
		server.WithTenants(tenants.NewHandler(tenants.NewService(repos.tenants))),
		server.WithApplications(applications.NewHandler(applications.NewService(repos.applications))),
		server.WithRBAC(rbac.NewHandler(rbac.NewService(repos.rbac))),
		server.WithOrgs(orgs.NewHandler(orgs.NewService(orgs.NewMemoryRepo()))),
		server.WithPolicy(policy.NewHandler(policy.NewService(policy.NewMemoryRepo()))),
		server.WithAudit(audit.NewHandler(audit.NewService(audit.NewMemoryRepo()))),
		server.WithGovernance(governance.NewHandler(governance.NewService(governance.NewMemoryRepo()))),
		server.WithSessions(sessions.NewHandler(sessions.NewService(sessions.NewMemoryRepo()))),
	)

	addr := ":8080"
	if v := os.Getenv("API_ADDR"); v != "" {
		addr = v
	}
	if err := server.Run(ctx, addr, handler); err != nil {
		logger.Error("server error", slog.String("error", err.Error()))
		os.Exit(1)
	}
	logger.Info("shutdown complete")
}