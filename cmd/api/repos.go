package main

import (
	"context"
	"log/slog"
	"os"

	"github.com/g-zenr/SSO/internal/applications"
	"github.com/g-zenr/SSO/internal/rbac"
	"github.com/g-zenr/SSO/internal/tenants"
	"github.com/jackc/pgx/v5/pgxpool"
)

// buildRepositories returns production repositories. If DATABASE_URL is set,
// it connects with the restricted runtime role and returns pgx-backed repos.
// Otherwise it falls back to in-memory repos (local/dev only) and logs a warning.
func buildRepositories(ctx context.Context, logger *slog.Logger) (tenants.Repository, applications.Repository, rbac.Repository) {
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		logger.Warn("DATABASE_URL not set; using in-memory repositories (local/dev only)")
		return tenants.NewMemoryRepo(), applications.NewMemoryRepo(), rbac.NewMemoryRepo()
	}
	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		logger.Error("failed to connect DATABASE_URL; falling back to in-memory", slog.String("error", err.Error()))
		return tenants.NewMemoryRepo(), applications.NewMemoryRepo(), rbac.NewMemoryRepo()
	}
	logger.Info("using pgx-backed repositories (restricted runtime role)")
	return tenants.NewPGRepo(pool), applications.NewPGRepo(pool), rbac.NewPGRepo(pool)
}