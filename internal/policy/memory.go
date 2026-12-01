package policy

import (
	"context"
	"sync"
)

// MemoryRepo is an in-memory Repository for tests/local dev.
type MemoryRepo struct {
	mu       sync.Mutex
	policies map[string]Policy
	versions map[string]Version
	polSeq   int
	verSeq   int
}

// NewMemoryRepo builds an empty repository.
func NewMemoryRepo() *MemoryRepo {
	return &MemoryRepo{policies: map[string]Policy{}, versions: map[string]Version{}}
}

func (m *MemoryRepo) CreatePolicy(ctx context.Context, p Policy) (Policy, error) {
	m.mu.Lock(); defer m.mu.Unlock()
	for _, e := range m.policies {
		if e.TenantID == p.TenantID && e.Key == p.Key {
			return Policy{}, ErrConflict
		}
	}
	m.polSeq++
	p.ID = "pol-" + itoa(m.polSeq)
	p.Status = "draft"
	m.policies[p.ID] = p
	return p, nil
}

func (m *MemoryRepo) GetPolicy(ctx context.Context, tenantID, id string) (Policy, error) {
	m.mu.Lock(); defer m.mu.Unlock()
	p, ok := m.policies[id]
	if !ok || p.TenantID != tenantID {
		return Policy{}, ErrNotFound
	}
	return p, nil
}

func (m *MemoryRepo) ListPolicies(ctx context.Context, tenantID string) ([]Policy, error) {
	m.mu.Lock(); defer m.mu.Unlock()
	var out []Policy
	for _, p := range m.policies {
		if p.TenantID == tenantID {
			out = append(out, p)
		}
	}
	return out, nil
}

func (m *MemoryRepo) NextVersion(ctx context.Context, tenantID, policyID string) (int, error) {
	m.mu.Lock(); defer m.mu.Unlock()
	max := 0
	for _, v := range m.versions {
		if v.PolicyID == policyID && v.Version > max {
			max = v.Version
		}
	}
	return max, nil
}

func (m *MemoryRepo) CreateVersion(ctx context.Context, tenantID string, v Version) (Version, error) {
	m.mu.Lock(); defer m.mu.Unlock()
	m.verSeq++
	v.ID = "ver-" + itoa(m.verSeq)
	m.versions[v.ID] = v
	return v, nil
}

func (m *MemoryRepo) GetVersion(ctx context.Context, tenantID, versionID string) (Version, error) {
	m.mu.Lock(); defer m.mu.Unlock()
	v, ok := m.versions[versionID]
	if !ok {
		return Version{}, ErrNotFound
	}
	p, ok := m.policies[v.PolicyID]
	if !ok || p.TenantID != tenantID {
		return Version{}, ErrNotFound
	}
	return v, nil
}

func (m *MemoryRepo) ListVersions(ctx context.Context, tenantID, policyID string) ([]Version, error) {
	m.mu.Lock(); defer m.mu.Unlock()
	var out []Version
	for _, v := range m.versions {
		if v.PolicyID == policyID {
			out = append(out, v)
		}
	}
	return out, nil
}

func (m *MemoryRepo) SetVersionStatus(ctx context.Context, tenantID, versionID, status string) error {
	m.mu.Lock(); defer m.mu.Unlock()
	v, ok := m.versions[versionID]
	if !ok {
		return ErrNotFound
	}
	v.Status = status
	m.versions[versionID] = v
	return nil
}

func (m *MemoryRepo) GetPublished(ctx context.Context, tenantID, policyID string) (Version, error) {
	m.mu.Lock(); defer m.mu.Unlock()
	for _, v := range m.versions {
		if v.PolicyID == policyID && v.Status == "published" {
			return v, nil
		}
	}
	return Version{}, ErrNoPublished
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