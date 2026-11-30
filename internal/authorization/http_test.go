package authz

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"
)

func doAuthorize(t *testing.T, h *Handler, body string) (int, authorizeResponse) {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/authorize", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	rw := httptest.NewRecorder()
	h.Authorize(rw, req)
	var resp authorizeResponse
	_ = decodeJSON(httptest.NewRequest(http.MethodGet, "/", rw.Body), &resp)
	return rw.Code, resp
}

func TestAuthorizeEndpointAllow(t *testing.T) {
	e, _ := NewOPAEngine()
	h := NewHandler(e)
	body := `{"tenant_id":"t1","subject_id":"u1","action":"document.read","resource":"document","resource_id":"d1","relationships":{"assigned_user":"u1"},"mfa":true,"step_up_fresh":true}`
	code, resp := doAuthorize(t, h, body)
	if code != http.StatusOK {
		t.Fatalf("expected 200 got %d", code)
	}
	if resp.Effect != Allow {
		t.Fatalf("expected allow, got %+v", resp)
	}
	if resp.DecisionID == "" {
		t.Fatal("expected decision id")
	}
}

func TestAuthorizeEndpointDefaultDeny(t *testing.T) {
	e, _ := NewOPAEngine()
	h := NewHandler(e)
	body := `{"tenant_id":"t1","subject_id":"u1","action":"document.read","resource":"document","resource_id":"d1"}`
	_, resp := doAuthorize(t, h, body)
	if resp.Effect != Deny {
		t.Fatalf("expected deny, got %+v", resp)
	}
}

func TestAuthorizeEndpointInvalidBodyDenies(t *testing.T) {
	e, _ := NewOPAEngine()
	h := NewHandler(e)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/authorize", bytes.NewBufferString(`{not json`))
	rw := httptest.NewRecorder()
	h.Authorize(rw, req)
	// Invalid body must be rejected with a client error, never a 200 allow.
	if rw.Code == http.StatusOK {
		t.Fatal("invalid body must not return 200")
	}
}