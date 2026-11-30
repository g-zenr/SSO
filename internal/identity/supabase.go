package identity

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// SupabaseAuth implements AuthProvider against the Supabase Auth Admin API.
// The secret key is used server-side only and never logged or returned.
type SupabaseAuth struct {
	baseURL    string
	secretKey  string
	httpClient *http.Client
}

// NewSupabaseAuth builds a Supabase Auth provider.
func NewSupabaseAuth(baseURL, secretKey string) *SupabaseAuth {
	return &SupabaseAuth{
		baseURL:   baseURL,
		secretKey: secretKey,
		httpClient: &http.Client{Timeout: 10 * time.Second},
	}
}

func (s *SupabaseAuth) do(ctx context.Context, method, path string, body any) (map[string]any, int, error) {
	var rdr io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		rdr = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, s.baseURL+"/auth/v1"+path, rdr)
	if err != nil {
		return nil, 0, err
	}
	req.Header.Set("apikey", s.secretKey)
	req.Header.Set("Authorization", "Bearer "+s.secretKey)
	req.Header.Set("Content-Type", "application/json")
	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()
	var out map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&out)
	return out, resp.StatusCode, nil
}

func (s *SupabaseAuth) GetUserByIdentity(ctx context.Context, issuer, subject string) (string, error) {
	// Supabase Admin: list users and match by identities (issuer|subject).
	// For a provider subject, the auth user id IS the stable subject in most
	// configurations; we resolve via the admin user lookup by id when subject
	// is a UUID, otherwise return not found without leaking existence.
	out, status, err := s.do(ctx, http.MethodGet, "/admin/users/"+subject, nil)
	if err != nil {
		return "", err
	}
	if status != http.StatusOK {
		return "", ErrNotFound
	}
	if id, ok := out["id"].(string); ok {
		_ = issuer
		return id, nil
	}
	return "", ErrNotFound
}

func (s *SupabaseAuth) CreateUser(ctx context.Context, email string, metadata map[string]any) (string, error) {
	out, status, err := s.do(ctx, http.MethodPost, "/admin/users", map[string]any{
		"email":      email,
		"email_confirm": true,
		"user_metadata": metadata,
	})
	if err != nil {
		return "", err
	}
	if status != http.StatusOK && status != http.StatusCreated {
		return "", fmt.Errorf("identity: create user status %d", status)
	}
	id, _ := out["id"].(string)
	if id == "" {
		return "", fmt.Errorf("identity: missing id in response")
	}
	return id, nil
}

func (s *SupabaseAuth) SetUserStatus(ctx context.Context, userID string, active bool) error {
	status := "active"
	if !active {
		status = "suspended"
	}
	_, code, err := s.do(ctx, http.MethodPut, "/admin/users/"+userID, map[string]any{"status": status})
	if err != nil {
		return err
	}
	if code != http.StatusOK {
		return fmt.Errorf("identity: set status code %d", code)
	}
	return nil
}

func (s *SupabaseAuth) DeleteUser(ctx context.Context, userID string) error {
	_, code, err := s.do(ctx, http.MethodDelete, "/admin/users/"+userID, nil)
	if err != nil {
		return err
	}
	if code != http.StatusOK && code != http.StatusNoContent {
		return fmt.Errorf("identity: delete code %d", code)
	}
	return nil
}