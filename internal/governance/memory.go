package governance

import (
	"context"
	"sync"
)

// MemoryRepo is an in-memory Repository for tests/local dev.
type MemoryRepo struct {
	mu       sync.Mutex
	requests map[string]AccessRequest
	seq      int
}

// NewMemoryRepo builds an empty repository.
func NewMemoryRepo() *MemoryRepo { return &MemoryRepo{requests: map[string]AccessRequest{}} }

func (m *MemoryRepo) Create(ctx context.Context, r AccessRequest) (AccessRequest, error) {
	m.mu.Lock(); defer m.mu.Unlock()
	m.seq++
	r.ID = "req-" + itoa(m.seq)
	m.requests[r.ID] = r
	return r, nil
}

func (m *MemoryRepo) Get(ctx context.Context, tenantID, id string) (AccessRequest, error) {
	m.mu.Lock(); defer m.mu.Unlock()
	r, ok := m.requests[id]
	if !ok || r.TenantID != tenantID {
		return AccessRequest{}, ErrNotFound
	}
	return r, nil
}

func (m *MemoryRepo) List(ctx context.Context, tenantID, status string) ([]AccessRequest, error) {
	m.mu.Lock(); defer m.mu.Unlock()
	var out []AccessRequest
	for _, r := range m.requests {
		if r.TenantID == tenantID && (status == "" || r.Status == status) {
			out = append(out, r)
		}
	}
	return out, nil
}

func (m *MemoryRepo) SetStatus(ctx context.Context, tenantID, id, status, approverID string) error {
	m.mu.Lock(); defer m.mu.Unlock()
	r, ok := m.requests[id]
	if !ok || r.TenantID != tenantID {
		return ErrNotFound
	}
	r.Status = status
	r.ApproverID = approverID
	m.requests[id] = r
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