package sso_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	sso "github.com/g-zenr/SSO/sdk/go"
)

func TestAuthorizeAllow(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/authorize" {
			t.Errorf("unexpected path %s", r.URL.Path)
		}
		json.NewEncoder(w).Encode(map[string]any{
			"decision_id": "dec_1", "effect": "allow", "reason_codes": []string{"allowed"},
			"policy_version": "v1", "obligations": []any{},
		})
	}))
	defer srv.Close()

	c := sso.New(sso.Config{BaseURL: srv.URL})
	d, err := c.Authorize(context.Background(), sso.AuthorizeInput{
		TenantID: "t1", SubjectID: "u1", Action: "document.read", Resource: "document", ResourceID: "d1",
	})
	if err != nil {
		t.Fatal(err)
	}
	if !d.Allowed() {
		t.Fatalf("expected allow, got %+v", d)
	}
}

func TestAuthorizeTransportErrorDenies(t *testing.T) {
	// Server closed immediately => transport error must yield deny (RES-001).
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	url := srv.URL
	srv.Close()

	c := sso.New(sso.Config{BaseURL: url})
	d, err := c.Authorize(context.Background(), sso.AuthorizeInput{TenantID: "t", SubjectID: "u", Action: "a", Resource: "r"})
	if err == nil {
		t.Fatal("expected error")
	}
	if d.Allowed() {
		t.Fatal("transport error must deny")
	}
}

func TestAuthorizeHTTPErrorDenies(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()
	c := sso.New(sso.Config{BaseURL: srv.URL})
	d, _ := c.Authorize(context.Background(), sso.AuthorizeInput{TenantID: "t", SubjectID: "u", Action: "a", Resource: "r"})
	if d.Allowed() {
		t.Fatal("http error must deny")
	}
}