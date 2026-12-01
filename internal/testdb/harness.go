// Package testdb provides helpers for pgx integration tests against a disposable
// local Postgres. It applies the auth stub + migrations as a superuser, enables
// login on the restricted sso_runtime role for the test database only, and
// returns a pool connected as that restricted role. NEVER used against hosted.
package testdb

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Setup applies migrations from the repo's supabase/ dir using adminURL, then
// returns a pool connected as the restricted runtime role using runtimeURL.
// The runtime role is granted LOGIN + password on the disposable DB only.
func Setup(adminURL, runtimeURL, repoRoot string) (*pgxpool.Pool, error) {
	ctx := context.Background()

	admin, err := pgxpool.New(ctx, adminURL)
	if err != nil {
		return nil, fmt.Errorf("admin pool: %w", err)
	}
	defer admin.Close()

	files := []string{"supabase/tests/local/00_auth_stub.sql"}
	migs, _ := filepath.Glob(filepath.Join(repoRoot, "supabase/migrations/000*.sql"))
	sort.Strings(migs)
	for _, m := range migs {
		rel, _ := filepath.Rel(repoRoot, m)
		files = append(files, filepath.ToSlash(rel))
	}
	for _, f := range files {
		b, err := os.ReadFile(filepath.Join(repoRoot, f))
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", f, err)
		}
		if _, err := admin.Exec(ctx, string(b)); err != nil {
			return nil, fmt.Errorf("apply %s: %w", f, err)
		}
	}
	if _, err := admin.Exec(ctx, "alter role sso_runtime login password 'runtime'"); err != nil {
		return nil, fmt.Errorf("enable runtime login: %w", err)
	}

	pool, err := pgxpool.New(ctx, runtimeURL)
	if err != nil {
		return nil, fmt.Errorf("runtime pool: %w", err)
	}
	return pool, nil
}

// MustSkip skips the test when integration env is not configured.
func MustSkip(t *testing.T) (adminURL, runtimeURL, repoRoot string) {
	t.Helper()
	adminURL = os.Getenv("TEST_ADMIN_URL")
	runtimeURL = os.Getenv("TEST_RUNTIME_URL")
	repoRoot = os.Getenv("TEST_REPO_ROOT")
	if adminURL == "" || runtimeURL == "" || repoRoot == "" {
		t.Skip("set TEST_ADMIN_URL, TEST_RUNTIME_URL, TEST_REPO_ROOT to run pgx integration tests")
	}
	return
}

// Reset truncates all iam/authz/policy/audit/governance tables (superuser).
func Reset(t *testing.T, adminURL string) {
	t.Helper()
	ctx := context.Background()
	db, err := pgxpool.New(ctx, adminURL)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer db.Close()
	tables := []string{
		"iam.sessions",
		"iam.group_members", "iam.groups", "iam.departments", "iam.organizations",
		"iam.memberships", "iam.profiles", "iam.service_principals",
		"iam.application_scopes", "iam.applications", "iam.tenants",
		"governance.access_requests",
		"authz.grants", "authz.role_assignments", "authz.role_permissions",
		"authz.roles", "authz.permissions",
		"policy.policy_approvals", "policy.policy_bindings", "policy.policy_versions",
		"policy.policies",
		"audit.decision_events", "audit.security_events",
	}
	for _, tbl := range tables {
		if _, err := db.Exec(ctx, fmt.Sprintf("truncate %s cascade", tbl)); err != nil {
			t.Fatalf("truncate %s: %v", tbl, err)
		}
	}
}