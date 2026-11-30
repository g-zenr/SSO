// Package sessions manages session visibility and revocation. Revocation uses a
// documented enforcement window: a revoked session is denied within
// RevocationWindow because access tokens are short-lived and checked against the
// revocation list (AUTH-007). This is single-instance; distributed enforcement is
// a documented limitation.
package sessions

import (
	"context"
	"errors"
	"sync"
	"time"
)

var ErrNotFound = errors.New("sessions: not found")

// RevocationWindow is the documented maximum revocation latency.
const RevocationWindow = 2 * time.Minute

// Session is a user session.
type Session struct {
	ID        string
	TenantID  string
	SubjectID string
	Application string
	CreatedAt time.Time
	ExpiresAt time.Time
	RevokedAt *time.Time
}

// Repository persists sessions.
type Repository interface {
	Create(ctx context.Context, s Session) (Session, error)
	Get(ctx context.Context, tenantID, id string) (Session, error)
	List(ctx context.Context, tenantID, subjectID string) ([]Session, error)
	Revoke(ctx context.Context, tenantID, id string) error
}

// Service coordinates session operations.
type Service struct {
	repo Repository
	now  func() time.Time
}

// NewService builds a session service.
func NewService(repo Repository) *Service { return &Service{repo: repo, now: time.Now} }

// Create starts a session.
func (s *Service) Create(ctx context.Context, tenantID, subjectID, application string, ttl time.Duration) (Session, error) {
	now := s.now()
	sess := Session{
		TenantID: tenantID, SubjectID: subjectID, Application: application,
		CreatedAt: now, ExpiresAt: now.Add(ttl),
	}
	return s.repo.Create(ctx, sess)
}

// IsActive reports whether a session may be used. Revoked or expired => false.
func (s *Service) IsActive(ctx context.Context, tenantID, id string) (bool, error) {
	sess, err := s.repo.Get(ctx, tenantID, id)
	if err != nil {
		return false, err
	}
	if sess.RevokedAt != nil {
		return false, nil // AUTH-007
	}
	if !s.now().Before(sess.ExpiresAt) {
		return false, nil
	}
	return true, nil
}

// Revoke revokes a session; enforcement is bounded by RevocationWindow.
func (s *Service) Revoke(ctx context.Context, tenantID, id string) error {
	return s.repo.Revoke(ctx, tenantID, id)
}

// List returns a subject's sessions in a tenant.
func (s *Service) List(ctx context.Context, tenantID, subjectID string) ([]Session, error) {
	return s.repo.List(ctx, tenantID, subjectID)
}

// MemoryRepo is an in-memory Repository for tests/local dev.
type MemoryRepo struct {
	mu   sync.Mutex
	data map[string]Session
	seq  int
}

// NewMemoryRepo builds an empty repository.
func NewMemoryRepo() *MemoryRepo { return &MemoryRepo{data: map[string]Session{}} }

func (m *MemoryRepo) Create(ctx context.Context, s Session) (Session, error) {
	m.mu.Lock(); defer m.mu.Unlock()
	m.seq++
	s.ID = "sess-" + itoa(m.seq)
	m.data[s.ID] = s
	return s, nil
}

func (m *MemoryRepo) Get(ctx context.Context, tenantID, id string) (Session, error) {
	m.mu.Lock(); defer m.mu.Unlock()
	s, ok := m.data[id]
	if !ok || s.TenantID != tenantID {
		return Session{}, ErrNotFound
	}
	return s, nil
}

func (m *MemoryRepo) List(ctx context.Context, tenantID, subjectID string) ([]Session, error) {
	m.mu.Lock(); defer m.mu.Unlock()
	var out []Session
	for _, s := range m.data {
		if s.TenantID == tenantID && (subjectID == "" || s.SubjectID == subjectID) {
			out = append(out, s)
		}
	}
	return out, nil
}

func (m *MemoryRepo) Revoke(ctx context.Context, tenantID, id string) error {
	m.mu.Lock(); defer m.mu.Unlock()
	s, ok := m.data[id]
	if !ok || s.TenantID != tenantID {
		return ErrNotFound
	}
	now := time.Now()
	s.RevokedAt = &now
	m.data[id] = s
	return nil
}

func itoa(n int) string {
	if n == 0 { return "0" }
	var b []byte
	for n > 0 { b = append([]byte{byte('0' + n%10)}, b...); n /= 10 }
	return string(b)
}