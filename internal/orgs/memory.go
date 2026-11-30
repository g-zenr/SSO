package orgs

import (
	"context"
	"sync"
)

// MemoryRepo is an in-memory Repository for tests/local dev.
type MemoryRepo struct {
	mu      sync.Mutex
	orgs    map[string]Organization
	depts   map[string]Department
	groups  map[string]Group
	members map[string]map[string]bool // groupID -> profileID -> true
	seq     int
}

// NewMemoryRepo builds an empty repository.
func NewMemoryRepo() *MemoryRepo {
	return &MemoryRepo{
		orgs: map[string]Organization{}, depts: map[string]Department{},
		groups: map[string]Group{}, members: map[string]map[string]bool{},
	}
}

func (m *MemoryRepo) next() string { m.seq++; return itoa(m.seq) }

func (m *MemoryRepo) CreateOrg(ctx context.Context, o Organization) (Organization, error) {
	m.mu.Lock(); defer m.mu.Unlock()
	o.ID = "org-" + m.next()
	m.orgs[o.ID] = o
	return o, nil
}

func (m *MemoryRepo) ListOrgs(ctx context.Context, tenantID string) ([]Organization, error) {
	m.mu.Lock(); defer m.mu.Unlock()
	var out []Organization
	for _, o := range m.orgs {
		if o.TenantID == tenantID {
			out = append(out, o)
		}
	}
	return out, nil
}

func (m *MemoryRepo) CreateDepartment(ctx context.Context, d Department) (Department, error) {
	m.mu.Lock(); defer m.mu.Unlock()
	d.ID = "dept-" + m.next()
	m.depts[d.ID] = d
	return d, nil
}

func (m *MemoryRepo) ListDepartments(ctx context.Context, tenantID string) ([]Department, error) {
	m.mu.Lock(); defer m.mu.Unlock()
	var out []Department
	for _, d := range m.depts {
		if d.TenantID == tenantID {
			out = append(out, d)
		}
	}
	return out, nil
}

func (m *MemoryRepo) CreateGroup(ctx context.Context, g Group) (Group, error) {
	m.mu.Lock(); defer m.mu.Unlock()
	for _, e := range m.groups {
		if e.TenantID == g.TenantID && e.Name == g.Name {
			return Group{}, ErrConflict
		}
	}
	g.ID = "grp-" + m.next()
	m.groups[g.ID] = g
	return g, nil
}

func (m *MemoryRepo) ListGroups(ctx context.Context, tenantID string) ([]Group, error) {
	m.mu.Lock(); defer m.mu.Unlock()
	var out []Group
	for _, g := range m.groups {
		if g.TenantID == tenantID {
			out = append(out, g)
		}
	}
	return out, nil
}

func (m *MemoryRepo) AddGroupMember(ctx context.Context, tenantID, groupID, profileID string) error {
	m.mu.Lock(); defer m.mu.Unlock()
	g, ok := m.groups[groupID]
	if !ok || g.TenantID != tenantID {
		return ErrNotFound
	}
	if m.members[groupID] == nil {
		m.members[groupID] = map[string]bool{}
	}
	m.members[groupID][profileID] = true
	return nil
}

func (m *MemoryRepo) ListGroupMembers(ctx context.Context, tenantID, groupID string) ([]string, error) {
	m.mu.Lock(); defer m.mu.Unlock()
	g, ok := m.groups[groupID]
	if !ok || g.TenantID != tenantID {
		return nil, ErrNotFound
	}
	var out []string
	for pid := range m.members[groupID] {
		out = append(out, pid)
	}
	return out, nil
}

func (m *MemoryRepo) RemoveGroupMember(ctx context.Context, tenantID, groupID, profileID string) error {
	m.mu.Lock(); defer m.mu.Unlock()
	g, ok := m.groups[groupID]
	if !ok || g.TenantID != tenantID {
		return ErrNotFound
	}
	delete(m.members[groupID], profileID)
	return nil
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b []byte
	for n > 0 {
		b = append([]byte{byte('0' + n%10)}, b...)
		n /= 10
	}
	return string(b)
}