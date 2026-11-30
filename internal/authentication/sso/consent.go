package sso

import (
	"context"
	"errors"
	"sync"
	"time"
)

var (
	ErrConsentDenied = errors.New("sso: consent denied")
	ErrConsentNotFound = errors.New("sso: consent not found")
)

// Consent records a user's grant/denial for an application's scopes.
type Consent struct {
	ID          string
	TenantID    string
	SubjectID   string
	Application string
	Scopes      []string
	Approved    bool
	CreatedAt   time.Time
}

// ConsentStore persists consents (in-memory for local/tests).
type ConsentStore interface {
	Save(ctx context.Context, c Consent) (Consent, error)
	Get(ctx context.Context, tenantID, subjectID, application string) (Consent, error)
}

// MemoryConsentStore is an in-memory ConsentStore.
type MemoryConsentStore struct {
	mu   sync.Mutex
	data map[string]Consent
	seq  int
}

// NewMemoryConsentStore builds an empty store.
func NewMemoryConsentStore() *MemoryConsentStore {
	return &MemoryConsentStore{data: map[string]Consent{}}
}

func (m *MemoryConsentStore) key(t, s, a string) string { return t + "|" + s + "|" + a }

func (m *MemoryConsentStore) Save(ctx context.Context, c Consent) (Consent, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.seq++
	c.ID = "consent-" + itoa(m.seq)
	c.CreatedAt = time.Now()
	m.data[m.key(c.TenantID, c.SubjectID, c.Application)] = c
	return c, nil
}

func (m *MemoryConsentStore) Get(ctx context.Context, tenantID, subjectID, application string) (Consent, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	c, ok := m.data[m.key(tenantID, subjectID, application)]
	if !ok {
		return Consent{}, ErrConsentNotFound
	}
	return c, nil
}

// RecordConsent stores an approval or denial (SSO-005: denial issues no tokens).
func RecordConsent(ctx context.Context, store ConsentStore, tenantID, subjectID, application string, scopes []string, approved bool) (Consent, error) {
	return store.Save(ctx, Consent{
		TenantID: tenantID, SubjectID: subjectID, Application: application,
		Scopes: scopes, Approved: approved,
	})
}

// CheckConsent returns nil only if an approving consent exists; otherwise denies.
func CheckConsent(ctx context.Context, store ConsentStore, tenantID, subjectID, application string) error {
	c, err := store.Get(ctx, tenantID, subjectID, application)
	if err != nil {
		return ErrConsentNotFound
	}
	if !c.Approved {
		return ErrConsentDenied
	}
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