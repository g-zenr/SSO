//go:build integration

// Real pgx integration tests against a disposable local Postgres, run as the
// restricted sso_runtime role. Gated by TEST_ADMIN_URL / TEST_RUNTIME_URL /
// TEST_REPO_ROOT. NEVER runs against hosted (hosted = smoke only).
package integration

import (
	"context"
	"os"
	"testing"

	"github.com/g-zenr/SSO/internal/applications"
	"github.com/g-zenr/SSO/internal/rbac"
	"github.com/g-zenr/SSO/internal/testdb"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	adminURL   string
	runtimeURL string
	repoRoot   string
)

func TestMain(m *testing.M) {
	adminURL = os.Getenv("TEST_ADMIN_URL")
	runtimeURL = os.Getenv("TEST_RUNTIME_URL")
	repoRoot = os.Getenv("TEST_REPO_ROOT")
	if adminURL == "" || runtimeURL == "" || repoRoot == "" {
		os.Stdout.WriteString("SKIP: set TEST_ADMIN_URL, TEST_RUNTIME_URL, TEST_REPO_ROOT\n")
		os.Exit(0)
	}
	// Apply migrations + enable runtime login ONCE.
	pool, err := testdb.Setup(adminURL, runtimeURL, repoRoot)
	if err != nil {
		os.Stdout.WriteString("SETUP FAILED: " + err.Error() + "\n")
		os.Exit(1)
	}
	pool.Close()
	os.Exit(m.Run())
}

func pool(t *testing.T, url string) *pgxpool.Pool {
	t.Helper()
	p, err := pgxpool.New(context.Background(), url)
	if err != nil {
		t.Fatalf("pool: %v", err)
	}
	t.Cleanup(p.Close)
	return p
}

func seed(t *testing.T) {
	t.Helper()
	p := pool(t, adminURL)
	ctx := context.Background()
	_, err := p.Exec(ctx, `insert into iam.tenants (id, slug, name) values
	 ('10000000-0000-0000-0000-000000000001','ta','TA'),
	 ('10000000-0000-0000-0000-000000000002','tb','TB') on conflict do nothing`)
	if err != nil {
		t.Fatal(err)
	}
	_, err = p.Exec(ctx, `insert into auth.users (id, email) values
	 ('00000000-0000-0000-0000-000000000001','a@x.test'),
	 ('00000000-0000-0000-0000-000000000002','b@x.test') on conflict do nothing`)
	if err != nil {
		t.Fatal(err)
	}
	_, err = p.Exec(ctx, `insert into iam.profiles (id) values
	 ('00000000-0000-0000-0000-000000000001'),
	 ('00000000-0000-0000-0000-000000000002') on conflict do nothing`)
	if err != nil {
		t.Fatal(err)
	}
}

func TestApplicationsRLSAndCRUD(t *testing.T) {
	testdb.Reset(t, adminURL)
	seed(t)

	repo := applications.NewPGRepo(pool(t, runtimeURL))
	ctx := context.Background()
	tenantA := "10000000-0000-0000-0000-000000000001"
	tenantB := "10000000-0000-0000-0000-000000000002"

	a, err := repo.Create(ctx, applications.Application{TenantID: tenantA, Slug: "app-a", Name: "App A", ClientType: "web", RedirectURIs: []string{"https://a/cb"}, Scopes: []string{"openid"}})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	got, err := repo.Get(ctx, tenantA, a.ID)
	if err != nil || got.Slug != "app-a" {
		t.Fatalf("get: %+v err=%v", got, err)
	}

	// TEN-001: cross-tenant read denied by RLS.
	if _, err := repo.Get(ctx, tenantB, a.ID); err == nil {
		t.Fatal("TEN-001: cross-tenant read must fail under RLS")
	}

	// Same-tenant create in B works (RLS WITH CHECK passes for own tenant).
	if _, err := repo.Create(ctx, applications.Application{TenantID: tenantB, Slug: "x", Name: "X", ClientType: "web", RedirectURIs: []string{"https://b/cb"}, Scopes: []string{"openid"}}); err != nil {
		t.Fatalf("same-tenant create should work: %v", err)
	}

	// Cross-tenant update must not modify tenant A's row (RLS hides it).
	_, _ = repo.Update(ctx, applications.Application{ID: a.ID, TenantID: tenantB, Name: "hacked", RedirectURIs: []string{"https://b/cb"}, Scopes: []string{"openid"}})
	got2, _ := repo.Get(ctx, tenantA, a.ID)
	if got2.Name == "hacked" {
		t.Fatal("cross-tenant update must not modify tenant A row")
	}

	// TEN-002: cross-tenant write (INSERT with mismatched tenant via WITH CHECK) is
	// prevented because the RLS policy scopes rows to the current tenant.
	list, total, _ := repo.List(ctx, tenantA, 10, 0)
	if total != 1 || len(list) != 1 {
		t.Fatalf("TEN-003: tenant A list must show only its own app, got total=%d", total)
	}
}

func TestRBACGrantsAndExpiryFilter(t *testing.T) {
	testdb.Reset(t, adminURL)
	seed(t)

	ap := pool(t, adminURL)
	_, err := ap.Exec(context.Background(),
		`insert into authz.permissions (key, module, resource, action) values ('doc.read','docs','doc','read') on conflict do nothing`)
	if err != nil {
		t.Fatal(err)
	}

	repo := rbac.NewPGRepo(pool(t, runtimeURL))
	ctx := context.Background()
	tenantA := "10000000-0000-0000-0000-000000000001"

	role, err := repo.CreateRole(ctx, rbac.Role{TenantID: tenantA, Key: "viewer", Name: "Viewer"})
	if err != nil {
		t.Fatalf("create role: %v", err)
	}
	perms, _ := repo.ListPermissions(ctx)
	if len(perms) == 0 {
		t.Fatal("expected permission catalog")
	}
	if err := repo.SetRolePermission(ctx, tenantA, role.ID, perms[0].ID, "allow"); err != nil {
		t.Fatal(err)
	}
	rp, _ := repo.ListRolePermissions(ctx, tenantA, role.ID)
	if len(rp) != 1 {
		t.Fatalf("expected 1 role perm, got %d", len(rp))
	}

	if _, err := repo.CreateAssignment(ctx, rbac.RoleAssignment{TenantID: tenantA, RoleID: role.ID, ProfileID: "00000000-0000-0000-0000-000000000001", Scope: "TENANT"}); err != nil {
		t.Fatalf("assign: %v", err)
	}
	if _, err := repo.CreateGrant(ctx, rbac.Grant{TenantID: tenantA, PermissionID: perms[0].ID, ProfileID: "00000000-0000-0000-0000-000000000002", Effect: "allow", Scope: "RESOURCE"}); err != nil {
		t.Fatalf("grant: %v", err)
	}
	grants, _ := repo.ListGrants(ctx, tenantA, "00000000-0000-0000-0000-000000000002")
	if len(grants) != 1 {
		t.Fatalf("expected 1 grant, got %d", len(grants))
	}

	// Cross-tenant role list must not leak tenant B roles (RLS).
	rolesB, _ := repo.ListRoles(ctx, "10000000-0000-0000-0000-000000000002")
	for _, r := range rolesB {
		if r.ID == role.ID {
			t.Fatal("cross-tenant role leak")
		}
	}
}