package rbac

import (
	"context"
	"sync"
)

// MemoryRepo is an in-memory Repository for tests.
type MemoryRepo struct {
	mu          sync.Mutex
	perms       map[string]Permission // id -> perm
	permByKey   map[string]string     // key -> id
	roles       map[string]Role       // id -> role
	rolePerms   map[string]map[string]string
	assignments map[string][]RoleAssignment
	grants      map[string][]Grant
	seq         int
}

// NewMemoryRepo builds an empty repository.
func NewMemoryRepo() *MemoryRepo {
	return &MemoryRepo{
		perms: map[string]Permission{}, permByKey: map[string]string{},
		roles: map[string]Role{}, rolePerms: map[string]map[string]string{},
		assignments: map[string][]RoleAssignment{}, grants: map[string][]Grant{},
	}
}

func (m *MemoryRepo) next() string { m.seq++; return itoa(m.seq) }

func (m *MemoryRepo) UpsertPermission(ctx context.Context, p Permission) (Permission, error) {
	m.mu.Lock(); defer m.mu.Unlock()
	if id, ok := m.permByKey[p.Key]; ok {
		p.ID = id
		m.perms[id] = p
		return p, nil
	}
	p.ID = "perm-" + m.next()
	m.perms[p.ID] = p
	m.permByKey[p.Key] = p.ID
	return p, nil
}

func (m *MemoryRepo) ListPermissions(ctx context.Context) ([]Permission, error) {
	m.mu.Lock(); defer m.mu.Unlock()
	var out []Permission
	for _, p := range m.perms { out = append(out, p) }
	return out, nil
}

func (m *MemoryRepo) CreateRole(ctx context.Context, r Role) (Role, error) {
	m.mu.Lock(); defer m.mu.Unlock()
	for _, e := range m.roles {
		if e.TenantID == r.TenantID && e.Key == r.Key { return Role{}, ErrConflict }
	}
	r.ID = "role-" + m.next()
	m.roles[r.ID] = r
	return r, nil
}

func (m *MemoryRepo) GetRole(ctx context.Context, tenantID, id string) (Role, error) {
	m.mu.Lock(); defer m.mu.Unlock()
	r, ok := m.roles[id]
	if !ok || (r.TenantID != "" && r.TenantID != tenantID) { return Role{}, ErrNotFound }
	return r, nil
}

func (m *MemoryRepo) ListRoles(ctx context.Context, tenantID string) ([]Role, error) {
	m.mu.Lock(); defer m.mu.Unlock()
	var out []Role
	for _, r := range m.roles {
		if r.TenantID == "" || r.TenantID == tenantID { out = append(out, r) }
	}
	return out, nil
}

func (m *MemoryRepo) SetRolePermission(ctx context.Context, tenantID, roleID, permissionID, effect string) error {
	m.mu.Lock(); defer m.mu.Unlock()
	if m.rolePerms[roleID] == nil { m.rolePerms[roleID] = map[string]string{} }
	m.rolePerms[roleID][permissionID] = effect
	return nil
}

func (m *MemoryRepo) ListRolePermissions(ctx context.Context, tenantID, roleID string) ([]Permission, error) {
	m.mu.Lock(); defer m.mu.Unlock()
	var out []Permission
	for pid := range m.rolePerms[roleID] {
		if p, ok := m.perms[pid]; ok { out = append(out, p) }
	}
	return out, nil
}

func (m *MemoryRepo) CreateAssignment(ctx context.Context, a RoleAssignment) (RoleAssignment, error) {
	m.mu.Lock(); defer m.mu.Unlock()
	a.ID = "asg-" + m.next()
	m.assignments[a.TenantID] = append(m.assignments[a.TenantID], a)
	return a, nil
}

func (m *MemoryRepo) ListAssignments(ctx context.Context, tenantID, profileID string) ([]RoleAssignment, error) {
	m.mu.Lock(); defer m.mu.Unlock()
	var out []RoleAssignment
	for _, a := range m.assignments[tenantID] {
		if a.ProfileID == profileID { out = append(out, a) }
	}
	return out, nil
}

func (m *MemoryRepo) CreateGrant(ctx context.Context, g Grant) (Grant, error) {
	m.mu.Lock(); defer m.mu.Unlock()
	g.ID = "grant-" + m.next()
	m.grants[g.TenantID] = append(m.grants[g.TenantID], g)
	return g, nil
}

func (m *MemoryRepo) ListGrants(ctx context.Context, tenantID, profileID string) ([]Grant, error) {
	m.mu.Lock(); defer m.mu.Unlock()
	var out []Grant
	for _, g := range m.grants[tenantID] {
		if g.ProfileID == profileID { out = append(out, g) }
	}
	return out, nil
}

func itoa(n int) string {
	if n == 0 { return "0" }
	var b []byte
	for n > 0 { b = append([]byte{byte('0' + n%10)}, b...); n /= 10 }
	return string(b)
}