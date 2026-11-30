package applications

import (
	"context"
	"sync"
	"time"
)

// MemoryRepo is an in-memory Repository for tests and local development. It
// enforces tenant scoping in the same way the RLS-backed pgx repo does.
type MemoryRepo struct {
	mu   sync.Mutex
	apps map[string]Application        // id -> app
	sps  map[string][]ServicePrincipal // tenant -> principals
	seq  int
}

// NewMemoryRepo builds an empty in-memory repository.
func NewMemoryRepo() *MemoryRepo {
	return &MemoryRepo{apps: map[string]Application{}, sps: map[string][]ServicePrincipal{}}
}

func (m *MemoryRepo) Create(ctx context.Context, a Application) (Application, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, e := range m.apps {
		if e.TenantID == a.TenantID && e.Slug == a.Slug {
			return Application{}, ErrConflict
		}
	}
	m.seq++
	a.ID = "app-" + itoa(m.seq)
	a.Status = "active"
	m.apps[a.ID] = a
	return a, nil
}

func (m *MemoryRepo) Get(ctx context.Context, tenantID, id string) (Application, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	a, ok := m.apps[id]
	if !ok || a.TenantID != tenantID {
		return Application{}, ErrNotFound
	}
	return a, nil
}

func (m *MemoryRepo) List(ctx context.Context, tenantID string, limit, offset int) ([]Application, int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var all []Application
	for _, a := range m.apps {
		if a.TenantID == tenantID {
			all = append(all, a)
		}
	}
	total := len(all)
	if offset > total {
		offset = total
	}
	end := offset + limit
	if end > total {
		end = total
	}
	return all[offset:end], total, nil
}

func (m *MemoryRepo) Update(ctx context.Context, a Application) (Application, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.apps[a.ID]; !ok {
		return Application{}, ErrNotFound
	}
	m.apps[a.ID] = a
	return a, nil
}

func (m *MemoryRepo) SetStatus(ctx context.Context, tenantID, id, status string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	a, ok := m.apps[id]
	if !ok || a.TenantID != tenantID {
		return ErrNotFound
	}
	a.Status = status
	m.apps[id] = a
	return nil
}

func (m *MemoryRepo) CreateServicePrincipal(ctx context.Context, sp ServicePrincipal) (ServicePrincipal, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.seq++
	sp.ID = "sp-" + itoa(m.seq)
	m.sps[sp.TenantID] = append(m.sps[sp.TenantID], sp)
	return sp, nil
}

func (m *MemoryRepo) ListServicePrincipals(ctx context.Context, tenantID, applicationID string) ([]ServicePrincipal, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []ServicePrincipal
	for _, sp := range m.sps[tenantID] {
		if applicationID == "" || sp.ApplicationID == applicationID {
			out = append(out, sp)
		}
	}
	return out, nil
}

func (m *MemoryRepo) RevokeServicePrincipal(ctx context.Context, tenantID, id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	list := m.sps[tenantID]
	for i, sp := range list {
		if sp.ID == id {
			now := time.Now()
			list[i].RevokedAt = &now
			m.sps[tenantID] = list
			return nil
		}
	}
	return ErrNotFound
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