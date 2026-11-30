package rbac

import (
	"context"
	"errors"
	"testing"
	"time"
)

func seed(t *testing.T, r *MemoryRepo) {
	t.Helper()
	ctx := context.Background()
	r.UpsertPermission(ctx, Permission{Key: "directory.employee.read", Module: "directory", Resource: "employee", Action: "read"})
	r.UpsertPermission(ctx, Permission{Key: "tenant.admin.write", Module: "tenant", Resource: "tenant", Action: "write", IsGuardrail: true})
}

func TestCreateRole(t *testing.T) {
	r := NewMemoryRepo()
	seed(t, r)
	svc := NewService(r)
	role, err := svc.CreateRole(context.Background(), "t1", CreateRoleInput{Key: "viewer", Name: "Viewer", Perms: []string{"directory.employee.read"}})
	if err != nil || role.IsSystem {
		t.Fatalf("create role: %+v err=%v", role, err)
	}
	perms, _ := r.ListRolePermissions(context.Background(), "t1", role.ID)
	if len(perms) != 1 {
		t.Fatalf("expected 1 perm, got %d", len(perms))
	}
}

func TestCannotGrantGuardrailPermission(t *testing.T) {
	r := NewMemoryRepo()
	seed(t, r)
	svc := NewService(r)
	_, err := svc.CreateRole(context.Background(), "t1", CreateRoleInput{Key: "evil", Name: "Evil", Perms: []string{"tenant.admin.write"}})
	if !errors.Is(err, ErrValidation) {
		t.Fatal("RBAC: guardrail permission must not be grantable via custom role")
	}
}

func TestSelfEscalationDenied(t *testing.T) {
	r := NewMemoryRepo()
	seed(t, r)
	svc := NewService(r)
	role, _ := svc.CreateRole(context.Background(), "t1", CreateRoleInput{Key: "admin", Name: "Admin"})
	_, err := svc.AssignRole(context.Background(), "t1", "user-1", AssignRoleInput{RoleID: role.ID, ProfileID: "user-1", Scope: ScopeTenant})
	if !errors.Is(err, ErrSelfEscalate) {
		t.Fatal("RBAC-002: self-escalation must be denied")
	}
}

func TestAssignRoleScoped(t *testing.T) {
	r := NewMemoryRepo()
	seed(t, r)
	svc := NewService(r)
	role, _ := svc.CreateRole(context.Background(), "t1", CreateRoleInput{Key: "viewer", Name: "Viewer"})
	a, err := svc.AssignRole(context.Background(), "t1", "admin-1", AssignRoleInput{RoleID: role.ID, ProfileID: "user-2", Scope: ScopeDepartment, ScopeRef: "dept-1"})
	if err != nil || a.Scope != ScopeDepartment {
		t.Fatalf("assign: %+v err=%v", a, err)
	}
}

func TestInvalidScopeRejected(t *testing.T) {
	r := NewMemoryRepo()
	seed(t, r)
	svc := NewService(r)
	role, _ := svc.CreateRole(context.Background(), "t1", CreateRoleInput{Key: "v", Name: "V"})
	_, err := svc.AssignRole(context.Background(), "t1", "a", AssignRoleInput{RoleID: role.ID, ProfileID: "b", Scope: "GALAXY"})
	if !errors.Is(err, ErrValidation) {
		t.Fatal("invalid scope must be rejected")
	}
}

func TestGrantExpiryExcluded(t *testing.T) {
	r := NewMemoryRepo()
	seed(t, r)
	svc := NewService(r)
	past := time.Now().Add(-time.Hour)
	_, err := svc.CreateGrant(context.Background(), "t1", "admin-1", GrantInput{PermissionKey: "directory.employee.read", ProfileID: "u2", Effect: "allow", Scope: ScopeResource, ExpiresAt: &past})
	if err != nil {
		t.Fatal(err)
	}
	grants, _ := svc.ListGrants(context.Background(), "t1", "u2", false, time.Now())
	if len(grants) != 0 {
		t.Fatal("RBAC-004: expired grant must be excluded")
	}
	grants, _ = svc.ListGrants(context.Background(), "t1", "u2", true, time.Now())
	if len(grants) != 1 {
		t.Fatal("includeExpired should return the grant")
	}
}

func TestGrantSelfEscalationDenied(t *testing.T) {
	r := NewMemoryRepo()
	seed(t, r)
	svc := NewService(r)
	_, err := svc.CreateGrant(context.Background(), "t1", "u1", GrantInput{PermissionKey: "directory.employee.read", ProfileID: "u1", Effect: "allow", Scope: ScopeTenant})
	if !errors.Is(err, ErrSelfEscalate) {
		t.Fatal("grant self-escalation must be denied")
	}
}

func TestExplicitDenyGrantAllowed(t *testing.T) {
	r := NewMemoryRepo()
	seed(t, r)
	svc := NewService(r)
	g, err := svc.CreateGrant(context.Background(), "t1", "admin-1", GrantInput{PermissionKey: "directory.employee.read", ProfileID: "u2", Effect: "deny", Scope: ScopeResource, ScopeRef: "doc-1"})
	if err != nil || g.Effect != "deny" {
		t.Fatalf("deny grant: %+v err=%v", g, err)
	}
}