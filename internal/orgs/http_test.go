package orgs

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
)

func router(repo Repository) http.Handler {
	r := chi.NewRouter()
	NewHandler(NewService(repo)).Routes(r)
	return r
}

func do(r http.Handler, method, path, tenant, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, bytes.NewReader([]byte(body)))
	if tenant != "" {
		req.Header.Set("X-Tenant-Id", tenant)
	}
	rw := httptest.NewRecorder()
	r.ServeHTTP(rw, req)
	return rw
}

func TestOrgLifecycle(t *testing.T) {
	r := router(NewMemoryRepo())
	rw := do(r, http.MethodPost, "/organizations", "t1", `{"name":"Acme"}`)
	if rw.Code != http.StatusCreated {
		t.Fatalf("create org: %d %s", rw.Code, rw.Body.String())
	}
	rw = do(r, http.MethodGet, "/organizations", "t1", "")
	if rw.Code != http.StatusOK {
		t.Fatalf("list org: %d", rw.Code)
	}
}

func TestRequiresTenant(t *testing.T) {
	r := router(NewMemoryRepo())
	rw := do(r, http.MethodPost, "/groups", "", `{"name":"g"}`)
	if rw.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 got %d", rw.Code)
	}
}

func TestGroupMembershipTenantIsolation(t *testing.T) {
	repo := NewMemoryRepo()
	r := router(repo)
	rw := do(r, http.MethodPost, "/groups", "t1", `{"name":"eng"}`)
	var g Group
	json.Unmarshal(rw.Body.Bytes(), &g)

	// t2 cannot add members to t1's group.
	rw2 := do(r, http.MethodPost, "/groups/"+g.ID+"/members", "t2", `{"profile_id":"u1"}`)
	if rw2.Code != http.StatusNotFound {
		t.Fatalf("cross-tenant member add must 404, got %d", rw2.Code)
	}
	// t1 can.
	rw3 := do(r, http.MethodPost, "/groups/"+g.ID+"/members", "t1", `{"profile_id":"u1"}`)
	if rw3.Code != http.StatusOK {
		t.Fatalf("expected 200 got %d", rw3.Code)
	}
	members, _ := NewService(repo).ListGroupMembers(context.Background(), "t1", g.ID)
	if len(members) != 1 || members[0] != "u1" {
		t.Fatalf("expected [u1], got %v", members)
	}
}

func TestDuplicateGroupConflict(t *testing.T) {
	r := router(NewMemoryRepo())
	do(r, http.MethodPost, "/groups", "t1", `{"name":"eng"}`)
	rw := do(r, http.MethodPost, "/groups", "t1", `{"name":"eng"}`)
	if rw.Code != http.StatusConflict {
		t.Fatalf("expected 409 got %d", rw.Code)
	}
}