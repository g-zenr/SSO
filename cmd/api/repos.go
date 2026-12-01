package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/g-zenr/SSO/internal/applications"
	"github.com/g-zenr/SSO/internal/audit"
	"github.com/g-zenr/SSO/internal/governance"
	"github.com/g-zenr/SSO/internal/orgs"
	"github.com/g-zenr/SSO/internal/platform/config"
	"github.com/g-zenr/SSO/internal/policy"
	"github.com/g-zenr/SSO/internal/rbac"
	"github.com/g-zenr/SSO/internal/sessions"
	"github.com/g-zenr/SSO/internal/tenants"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ErrNoDatabase is returned when a required DATABASE_URL is missing.
var ErrNoDatabase = errors.New("DATABASE_URL is required for this environment")

// repoSet bundles the repositories with a shutdown function.
type repoSet struct {
	tenants      tenants.Repository
	applications applications.Repository
	rbac         rbac.Repository
	orgs         orgs.Repository
	policy       policy.Repository
	audit        audit.Repository
	governance   governance.Repository
	sessions     sessions.Repository
	close        func()
	ready        func(context.Context) error
}

// buildRepositories constructs repositories with fail-safe semantics:
//   - Production/hosted: DATABASE_URL is mandatory; connection, schema and
//     runtime-role privileges are verified with a bounded check. Any failure
//     aborts startup (no memory fallback).
//   - Development/test: DATABASE_URL is used if present (same verification);
//     otherwise in-memory repositories are used only in this explicit mode.
//
// Database outages NEVER trigger a memory fallback.
func buildRepositories(ctx context.Context, cfg config.Config, logger *slog.Logger) (*repoSet, error) {
	dbURL := os.Getenv("DATABASE_URL")
	isProd := cfg.AppEnv == config.ModeProduction

	if dbURL == "" {
		if isProd {
			return nil, ErrNoDatabase
		}
		// Explicit dev/test mode only.
		logger.Warn("DATABASE_URL not set; using in-memory repositories (development/test only)")
		return &repoSet{
			tenants:      tenants.NewMemoryRepo(),
			applications: applications.NewMemoryRepo(),
			rbac:         rbac.NewMemoryRepo(),
			orgs:         orgs.NewMemoryRepo(),
			policy:       policy.NewMemoryRepo(),
			audit:        audit.NewMemoryRepo(),
			governance:   governance.NewMemoryRepo(),
			sessions:     sessions.NewMemoryRepo(),
			close:        func() {},
			ready:        func(context.Context) error { return nil },
		}, nil
	}

	pool, err := newVerifiedPool(ctx, dbURL, logger)
	if err != nil {
		return nil, err // fail closed; never fall back
	}
	return &repoSet{
		tenants:      tenants.NewPGRepo(pool),
		applications: applications.NewPGRepo(pool),
		rbac:         rbac.NewPGRepo(pool),
		orgs:         orgs.NewPGRepo(pool),
		policy:       policy.NewPGRepo(pool),
		audit:        audit.NewPGRepo(pool),
		governance:   governance.NewPGRepo(pool),
		sessions:     sessions.NewPGRepo(pool),
		close:        pool.Close,
		ready: func(ctx context.Context) error {
			rctx, cancel := context.WithTimeout(ctx, 3*time.Second)
			defer cancel()
			return pool.Ping(rctx)
		},
	}, nil
}

// newVerifiedPool connects with a bounded timeout and verifies schema
// compatibility and runtime-role privilege boundaries before returning.
func newVerifiedPool(ctx context.Context, dbURL string, logger *slog.Logger) (*pgxpool.Pool, error) {
	cfg, err := pgxpool.ParseConfig(dbURL)
	if err != nil {
		// Do not echo the raw value (may contain credentials).
		return nil, errors.New("invalid DATABASE_URL (parse error)")
	}
	// Bounded connect + health check.
	connectCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	pool, err := pgxpool.NewWithConfig(connectCtx, cfg)
	if err != nil {
		return nil, fmt.Errorf("database connect failed: %w", err)
	}
	pingCtx, pingCancel := context.WithTimeout(ctx, 5*time.Second)
	defer pingCancel()
	if err := pool.Ping(pingCtx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("database ping failed: %w", err)
	}
	if err := verifySchemaAndPrivileges(connectCtx, pool); err != nil {
		pool.Close()
		return nil, err
	}
	logger.Info("database verified (schema + runtime-role privileges)")
	return pool, nil
}

// verifySchemaAndPrivileges asserts the required private schema exists and the
// connecting role is properly restricted (DB-001, DB-002).
func verifySchemaAndPrivileges(ctx context.Context, pool *pgxpool.Pool) error {
	var hasSchema bool
	if err := pool.QueryRow(ctx,
		`select exists(select 1 from information_schema.schemata where schema_name='iam')`).Scan(&hasSchema); err != nil {
		return fmt.Errorf("schema check failed: %w", err)
	}
	if !hasSchema {
		return errors.New("schema compatibility check failed: iam schema missing")
	}
	var super, bypass, canCreateRole bool
	if err := pool.QueryRow(ctx,
		`select rolsuper, rolbypassrls, rolcreaterole from pg_roles where rolname = current_user`).
		Scan(&super, &bypass, &canCreateRole); err != nil {
		return fmt.Errorf("privilege check failed: %w", err)
	}
	if super {
		return errors.New("runtime role must not be a superuser")
	}
	if bypass {
		return errors.New("runtime role must not have BYPASSRLS")
	}
	if canCreateRole {
		return errors.New("runtime role must not manage roles")
	}
	// Confirm the runtime role cannot create tables in the iam schema.
	var mayCreate bool
	if err := pool.QueryRow(ctx,
		`select has_schema_privilege(current_user,'iam','CREATE')`).Scan(&mayCreate); err != nil {
		return fmt.Errorf("schema privilege check failed: %w", err)
	}
	if mayCreate {
		return errors.New("runtime role must not be able to modify the iam schema")
	}
	return nil
}

func firstNonEmpty(s string) string { return s }