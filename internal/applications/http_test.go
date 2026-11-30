package applications

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
)

func router(repo Repository) http.Handler {
	r := chi.NewRouter()
	NewHandler(NewService(repo)).Routes(r)
	return r
}

func doReq(r http.Handler, method, path, tenant, body string) *httptest.ResponseRecorder {
	var b *bytes.Reader
	if body != "" {
		b = bytes.NewReader([]byte(body))
	} else {
		b = bytes.NewReader(nil)
	}
	req := httptest.NewRequest(method, path, b)
	if tenant != "" {
		req.Header.Set("X-Tenant-Id", tenant)
	}
	rw := httptest.NewRecorder()
	r.ServeHTTP(rw, req)
	return rw
}

func TestCreateApplication(t *testing.T) {
	r := router(NewMemoryRepo())
	rw := doReq(r, http.MethodPost, "/applications", "t1",
		`{"slug":"app-a","name":"App A","client_type":"web","redirect_uris":["https://app-a.example/cb"]}`)
	if rw.Code != http.StatusCreated {
		t.Fatalf("expected 201 got %d: %s", rw.Code, rw.Body.String())
	}
}

func TestCreateRequiresTenant(t *testing.T) {
	r := router(NewMemoryRepo())
	rw := doReq(r, http.MethodPost, "/applications", "", `{"slug":"x","name":"X"}`)
	if rw.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 got %d", rw.Code)
	}
}

func TestRedirectURIRejectsWildcard(t *testing.T) {
	r := router(NewMemoryRepo())
	rw := doReq(r, http.MethodPost, "/applications", "t1",
		`{"slug":"x","name":"X","redirect_uris":["https://*.example/cb"]}`)
	if rw.Code != http.StatusBadRequest {
		t.Fatalf("SSO-002: expected 400 got %d", rw.Code)
	}
}

func TestRedirectURIRejectsInsecure(t *testing.T) {
	r := router(NewMemoryRepo())
	rw := doReq(r, http.MethodPost, "/applications", "t1",
		`{"slug":"y","name":"Y","redirect_uris":["ftp://x/cb"]}`)
	if rw.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 got %d", rw.Code)
	}
}

func TestListPaginationAndTenantIsolation(t *testing.T) {
	repo := NewMemoryRepo()
	r := router(repo)
	doReq(r, http.MethodPost, "/applications", "t1", `{"slug":"a","name":"A"}`)
	doReq(r, http.MethodPost, "/applications", "t2", `{"slug":"b","name":"B"}`)
	rw := doReq(r, http.MethodGet, "/applications?limit=10", "t1", "")
	var resp struct {
		Items []Application `json:"items"`
		Total int           `json:"total"`
	}
	json.Unmarshal(rw.Body.Bytes(), &resp)
	if resp.Total != 1 || len(resp.Items) != 1 {
		t.Fatalf("TENANT isolation: expected 1 item for t1, got %+v", resp)
	}
}

func TestGetCrossTenantDenied(t *testing.T) {
	repo := NewMemoryRepo()
	r := router(repo)
	rw := doReq(r, http.MethodPost, "/applications", "t1", `{"slug":"a","name":"A"}`)
	var created Application
	json.Unmarshal(rw.Body.Bytes(), &created)
	rw2 := doReq(r, http.MethodGet, "/applications/"+created.ID, "t2", "")
	if rw2.Code != http.StatusNotFound {
		t.Fatalf("cross-tenant get must 404, got %d", rw2.Code)
	}
}

func TestServicePrincipalSecretHashed(t *testing.T) {
	repo := NewMemoryRepo()
	r := router(repo)
	rw := doReq(r, http.MethodPost, "/applications", "t1", `{"slug":"a","name":"A"}`)
	var app Application
	json.Unmarshal(rw.Body.Bytes(), &app)

	rw2 := doReq(r, http.MethodPost, "/applications/"+app.ID+"/service-principals", "t1", `{"name":"svc"}`)
	if rw2.Code != http.StatusCreated {
		t.Fatalf("expected 201 got %d", rw2.Code)
	}
	var spResp struct {
		ServicePrincipal ServicePrincipal `json:"service_principal"`
		Secret           string           `json:"secret"`
	}
	json.Unmarshal(rw2.Body.Bytes(), &spResp)
	if spResp.Secret == "" || !strings.HasPrefix(spResp.Secret, "sp_") {
		t.Fatalf("expected plaintext secret once, got %q", spResp.Secret)
	}
	if spResp.ServicePrincipal.SecretHash == spResp.Secret {
		t.Fatal("secret must be hashed, not stored in plaintext")
	}
	if HashSecret(spResp.Secret) != spResp.ServicePrincipal.SecretHash {
		t.Fatal("hash mismatch")
	}
}

func TestSuspendApplication(t *testing.T) {
	repo := NewMemoryRepo()
	r := router(repo)
	rw := doReq(r, http.MethodPost, "/applications", "t1", `{"slug":"a","name":"A"}`)
	var app Application
	json.Unmarshal(rw.Body.Bytes(), &app)
	rw2 := doReq(r, http.MethodPost, "/applications/"+app.ID+"/suspend", "t1", "")
	if rw2.Code != http.StatusOK {
		t.Fatalf("expected 200 got %d", rw2.Code)
	}
	got, _ := NewService(repo).Get(context.Background(), "t1", app.ID)
	if got.Status != "suspended" {
		t.Fatalf("expected suspended, got %q", got.Status)
	}
}