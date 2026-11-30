package tenants

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
)

func router(repo *fakeRepo) http.Handler {
	r := chi.NewRouter()
	NewHandler(NewService(repo)).Routes(r)
	return r
}

func TestCreateEndpoint(t *testing.T) {
	r := router(newFakeRepo())
	req := httptest.NewRequest(http.MethodPost, "/tenants", bytes.NewBufferString(`{"slug":"acme","name":"Acme"}`))
	rw := httptest.NewRecorder()
	r.ServeHTTP(rw, req)
	if rw.Code != http.StatusCreated {
		t.Fatalf("expected 201 got %d", rw.Code)
	}
}

func TestGetRequiresAuth(t *testing.T) {
	r := router(newFakeRepo())
	req := httptest.NewRequest(http.MethodGet, "/tenants/t-acme", nil)
	rw := httptest.NewRecorder()
	r.ServeHTTP(rw, req)
	if rw.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 got %d", rw.Code)
	}
}

func TestGetNonMemberDenied(t *testing.T) {
	repo := newFakeRepo()
	svc := NewService(repo)
	created, _ := svc.Create(nil, "acme", "Acme")
	r := router(repo)
	req := httptest.NewRequest(http.MethodGet, "/tenants/"+created.ID, nil)
	req.Header.Set("X-Profile-Id", "outsider")
	rw := httptest.NewRecorder()
	r.ServeHTTP(rw, req)
	if rw.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for non-member got %d", rw.Code)
	}
}