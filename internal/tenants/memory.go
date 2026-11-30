package tenants

import (
	"context"
	"sync"
)

// MemoryRepo is an in-memory Repository for tests and local development.
type MemoryRepo struct {
	mu      sync.Mutex
	tenants map[string]Tenant
	members map[string]bool
	seq     int
}

// NewMemoryRepo builds an empty in-memory repository.
func NewMemoryRepo() *MemoryRepo {
	return &MemoryRepo{tenants: map[string]Tenant{}, members: map[string]bool{}}
}

func (m *MemoryRepo) Create(ctx context.Context, t Tenant) (Tenant, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.seq++
	t.ID = "t-" + itoa(m.seq)
	if t.Status == "" {
		t.Status = "active"
	}
	m.tenants[t.ID] = t
	return t, nil
}

func (m *MemoryRepo) Get(ctx context.Context, id string) (Tenant, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	t, ok := m.tenants[id]
	if !ok {
		return Tenant{}, ErrNotFound
	}
	return t, nil
}

func (m *MemoryRepo) List(ctx context.Context) ([]Tenant, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []Tenant
	for _, t := range m.tenants {
		out = append(out, t)
	}
	return out, nil
}

func (m *MemoryRepo) IsActiveMember(ctx context.Context, tenantID, profileID string) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.members[tenantID+"|"+profileID], nil
}

// SetMember toggles membership (test/local helper).
func (m *MemoryRepo) SetMember(tenantID, profileID string, active bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.members[tenantID+"|"+profileID] = active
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