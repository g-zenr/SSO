package main

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"testing"

	"github.com/g-zenr/SSO/internal/platform/config"
)

func testLogger() *slog.Logger { return slog.New(slog.NewTextHandler(&strings.Builder{}, nil)) }

func TestProductionRequiresDatabase(t *testing.T) {
	t.Setenv("DATABASE_URL", "")
	cfg := config.Config{AppEnv: config.ModeProduction}
	_, err := buildRepositories(context.Background(), cfg, testLogger())
	if !errors.Is(err, ErrNoDatabase) {
		t.Fatalf("ENV: production without DATABASE_URL must fail, got %v", err)
	}
}

func TestDevAllowsMemoryWithoutDatabase(t *testing.T) {
	t.Setenv("DATABASE_URL", "")
	cfg := config.Config{AppEnv: config.ModeDevelopment}
	repos, err := buildRepositories(context.Background(), cfg, testLogger())
	if err != nil {
		t.Fatalf("dev without DATABASE_URL should use memory, got %v", err)
	}
	if repos.tenants == nil || repos.applications == nil || repos.rbac == nil {
		t.Fatal("expected non-nil memory repositories")
	}
	repos.close()
}

func TestInvalidDatabaseURLFailsSafe(t *testing.T) {
	t.Setenv("DATABASE_URL", "not-a-valid-url")
	cfg := config.Config{AppEnv: config.ModeProduction}
	_, err := buildRepositories(context.Background(), cfg, testLogger())
	if err == nil {
		t.Fatal("invalid DATABASE_URL must fail")
	}
	// Must not leak the credential/URL value.
	if strings.Contains(err.Error(), "not-a-valid-url") {
		t.Fatalf("error must not expose the URL: %v", err)
	}
}

func TestUnreachableDatabaseFailsClosed(t *testing.T) {
	// Port 1 is not listening; connect must fail and NOT fall back to memory.
	t.Setenv("DATABASE_URL", "postgresql://user:p@ssw0rdUNIQUE@127.0.0.1:1/postgres?sslmode=disable&connect_timeout=2")
	cfg := config.Config{AppEnv: config.ModeProduction}
	_, err := buildRepositories(context.Background(), cfg, testLogger())
	if err == nil {
		t.Fatal("unreachable DB must fail closed (no memory fallback)")
	}
	if strings.Contains(err.Error(), "p@ssw0rdUNIQUE") {
		t.Fatalf("error must not leak password: %v", err)
	}
}

func TestDevInvalidDatabaseFailsSafe(t *testing.T) {
	// Even in dev, an invalid DATABASE_URL must not silently fall back.
	t.Setenv("DATABASE_URL", "://bad")
	cfg := config.Config{AppEnv: config.ModeDevelopment}
	_, err := buildRepositories(context.Background(), cfg, testLogger())
	if err == nil {
		t.Fatal("invalid DATABASE_URL in dev must fail, not fall back")
	}
}