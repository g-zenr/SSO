package audit

import (
	"context"
	"sync"
)

// MemoryRepo is an in-memory append-only Repository for tests/local dev.
// It exposes no Update/Delete, mirroring the append-only grant model.
type MemoryRepo struct {
	mu     sync.Mutex
	events []Event
	seq    int
}

// NewMemoryRepo builds an empty repository.
func NewMemoryRepo() *MemoryRepo { return &MemoryRepo{} }

func (m *MemoryRepo) Append(ctx context.Context, e Event) (Event, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.seq++
	e.ID = "evt-" + itoa(m.seq)
	m.events = append(m.events, e)
	return e, nil
}

func (m *MemoryRepo) Search(ctx context.Context, tenantID string, f SearchFilter, limit, offset int) ([]Event, int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var matched []Event
	for _, e := range m.events {
		if e.TenantID != tenantID {
			continue
		}
		if f.Action != "" && e.Action != f.Action {
			continue
		}
		if f.Decision != "" && e.Decision != f.Decision {
			continue
		}
		if f.ActorID != "" && e.ActorID != f.ActorID {
			continue
		}
		if f.CorrelationID != "" && e.CorrelationID != f.CorrelationID {
			continue
		}
		matched = append(matched, e)
	}
	total := len(matched)
	if offset > total {
		offset = total
	}
	end := offset + limit
	if end > total {
		end = total
	}
	return matched[offset:end], total, nil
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