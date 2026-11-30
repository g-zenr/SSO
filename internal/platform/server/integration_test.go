package server

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/g-zenr/SSO/internal/applications"
	authz "github.com/g-zenr/SSO/internal/authorization"
	"github.com/g-zenr/SSO/internal/platform/config"
	"github.com/g-zenr/SSO/internal/platform/health"
	"github.com/g-zenr/SSO/internal/tenants"
)

// TestFullAPIIntegration boots the real router with all domains and exercises a
// cross-domain flow: create tenant -> create app -> create role -> authorize.
func TestFullAPIIntegration(t *testing.T) {
	cfg := config.Config{AppEnv: config.ModeTest, AllowedOrigins: []string{"http://localhost"}}
	engine, err := authz.NewOPAEngine()
	if err != nil {
		t.Fatal(err)
	}
	r := New(cfg, health.New(),
		WithAuthorization(authz.NewHandler(engine)),
		WithTenants(tenants.NewHandler(tenants.NewService(tenants.NewMemoryRepo()))),
		WithApplications(applications.NewHandler(applications.NewService(applications.NewMemoryRepo()))),
	)

	// 1. Create a tenant.
	rw := doJSON(t, r, http.MethodPost, "/api/v1/tenants", "t1", `{"slug":"acme","name":"Acme"}`)
	if rw.Code != http.StatusCreated {
		t.Fatalf("create tenant: %d %s", rw.Code, rw.Body.String())
	}
	var tenant tenants.Tenant
	json.Unmarshal(rw.Body.Bytes(), &tenant)

	// 2. Create an application under that tenant.
	rw = doJSON(t, r, http.MethodPost, "/api/v1/applications", tenant.ID,
		`{"slug":"app-a","name":"App A","redirect_uris":["https://app-a.example/cb"]}`)
	if rw.Code != http.StatusCreated {
		t.Fatalf("create app: %d %s", rw.Code, rw.Body.String())
	}

	// 3. Authorize a request (default-deny with no matching attributes).
	rw = doJSON(t, r, http.MethodPost, "/api/v1/authorize", "",
		`{"tenant_id":"`+tenant.ID+`","subject_id":"u1","action":"document.read","resource":"document","resource_id":"d1"}`)
	if rw.Code != http.StatusOK {
		t.Fatalf("authorize: %d", rw.Code)
	}
	var dec struct {
		Effect string `json:"effect"`
	}
	json.Unmarshal(rw.Body.Bytes(), &dec)
	if dec.Effect != "deny" {
		t.Fatalf("expected default deny, got %+v", dec)
	}
}

func doJSON(t *testing.T, r http.Handler, method, path, tenant, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, bytes.NewReader([]byte(body)))
	req.Header.Set("Content-Type", "application/json")
	if tenant != "" {
		req.Header.Set("X-Tenant-Id", tenant)
	}
	rw := httptest.NewRecorder()
	r.ServeHTTP(rw, req)
	return rw
}