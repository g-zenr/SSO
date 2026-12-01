package governance

import (
	"context"
	"sync"
)

// MemoryReviewRepo is an in-memory ReviewRepository for tests.
type MemoryReviewRepo struct {
	mu      sync.Mutex
	reviews map[string]AccessReview
	seq     int
}

// NewMemoryReviewRepo builds an empty review repository.
func NewMemoryReviewRepo() *MemoryReviewRepo { return &MemoryReviewRepo{reviews: map[string]AccessReview{}} }

func (m *MemoryReviewRepo) CreateReview(ctx context.Context, r AccessReview) (AccessReview, error) {
	m.mu.Lock(); defer m.mu.Unlock()
	m.seq++
	r.ID = "rev-" + itoa(m.seq)
	m.reviews[r.ID] = r
	return r, nil
}

func (m *MemoryReviewRepo) GetReview(ctx context.Context, tenantID, id string) (AccessReview, error) {
	m.mu.Lock(); defer m.mu.Unlock()
	r, ok := m.reviews[id]
	if !ok || r.TenantID != tenantID {
		return AccessReview{}, ErrReviewNotFound
	}
	return r, nil
}

func (m *MemoryReviewRepo) ListReviews(ctx context.Context, tenantID string) ([]AccessReview, error) {
	m.mu.Lock(); defer m.mu.Unlock()
	var out []AccessReview
	for _, r := range m.reviews {
		if r.TenantID == tenantID {
			out = append(out, r)
		}
	}
	return out, nil
}

func (m *MemoryReviewRepo) CompleteReview(ctx context.Context, tenantID, id string, decisions map[string]string) error {
	m.mu.Lock(); defer m.mu.Unlock()
	r, ok := m.reviews[id]
	if !ok || r.TenantID != tenantID {
		return ErrReviewNotFound
	}
	r.Status = "completed"
	r.Decisions = decisions
	m.reviews[id] = r
	return nil
}