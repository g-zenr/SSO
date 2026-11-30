package identity

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSupabaseCreateAndResolve(t *testing.T) {
	var created map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/auth/v1/admin/users":
			json.NewDecoder(r.Body).Decode(&created)
			w.WriteHeader(http.StatusCreated)
			json.NewEncoder(w).Encode(map[string]any{"id": "user-123"})
		case r.Method == http.MethodGet && r.URL.Path == "/auth/v1/admin/users/user-123":
			json.NewEncoder(w).Encode(map[string]any{"id": "user-123"})
		case r.Method == http.MethodPut && r.URL.Path == "/auth/v1/admin/users/user-123":
			json.NewDecoder(r.Body).Decode(&created)
			json.NewEncoder(w).Encode(map[string]any{"id": "user-123"})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	a := NewSupabaseAuth(srv.URL, "secret-key")
	id, err := a.CreateUser(context.Background(), "alice@example.test", map[string]any{"display_name": "Alice"})
	if err != nil || id != "user-123" {
		t.Fatalf("create: id=%q err=%v", id, err)
	}
	if created["email"] != "alice@example.test" {
		t.Fatalf("expected email in request, got %v", created)
	}
	got, err := a.GetUserByIdentity(context.Background(), "iss", "user-123")
	if err != nil || got != "user-123" {
		t.Fatalf("resolve: got=%q err=%v", got, err)
	}
	if err := a.SetUserStatus(context.Background(), "user-123", false); err != nil {
		t.Fatal(err)
	}
	if created["status"] != "suspended" {
		t.Fatalf("expected suspended status, got %v", created)
	}
}

func TestSupabaseNotFound(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()
	a := NewSupabaseAuth(srv.URL, "k")
	if _, err := a.GetUserByIdentity(context.Background(), "iss", "missing"); err == nil {
		t.Fatal("expected not found")
	}
}

func TestSupabaseSecretInHeader(t *testing.T) {
	var gotKey string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotKey = r.Header.Get("apikey")
		json.NewEncoder(w).Encode(map[string]any{"id": "u"})
	}))
	defer srv.Close()
	a := NewSupabaseAuth(srv.URL, "server-secret")
	_, _ = a.GetUserByIdentity(context.Background(), "iss", "u")
	if gotKey != "server-secret" {
		t.Fatalf("expected secret in apikey header, got %q", gotKey)
	}
}