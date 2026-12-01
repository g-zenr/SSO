package authz

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAuthorizeBatchMixed(t *testing.T) {
	e, _ := NewOPAEngine()
	h := NewHandler(e)
	body := `{"requests":[
		{"tenant_id":"t1","subject_id":"u1","action":"document.read","resource":"document","resource_id":"d1","relationships":{"assigned_user":"u1"},"mfa":true,"step_up_fresh":true},
		{"tenant_id":"t1","subject_id":"u1","action":"document.read","resource":"document","resource_id":"d2"}
	]}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/authorize/batch", bytes.NewBufferString(body))
	rw := httptest.NewRecorder()
	h.AuthorizeBatch(rw, req)
	if rw.Code != http.StatusOK {
		t.Fatalf("expected 200 got %d", rw.Code)
	}
	var resp struct {
		Results []authorizeResponse `json:"results"`
	}
	decodeJSON(httptest.NewRequest(http.MethodGet, "/", rw.Body), &resp)
	if len(resp.Results) != 2 {
		t.Fatalf("expected 2 results, got %d", len(resp.Results))
	}
	if resp.Results[0].Effect != Allow {
		t.Fatalf("first should allow, got %+v", resp.Results[0])
	}
	if resp.Results[1].Effect != Deny {
		t.Fatalf("second should deny (default), got %+v", resp.Results[1])
	}
}

func TestAuthorizeBatchEmptyRejected(t *testing.T) {
	e, _ := NewOPAEngine()
	h := NewHandler(e)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/authorize/batch", bytes.NewBufferString(`{"requests":[]}`))
	rw := httptest.NewRecorder()
	h.AuthorizeBatch(rw, req)
	if rw.Code == http.StatusOK {
		t.Fatal("empty batch must be rejected")
	}
}

func TestAuthorizeBatchTooLarge(t *testing.T) {
	e, _ := NewOPAEngine()
	h := NewHandler(e)
	// 101 requests
	req := httptest.NewRequest(http.MethodPost, "/api/v1/authorize/batch", bytes.NewBufferString(`{"requests":[`+repeat(`{"tenant_id":"t","subject_id":"u","action":"a","resource":"r"}`, 101)+`]}`))
	rw := httptest.NewRecorder()
	h.AuthorizeBatch(rw, req)
	if rw.Code == http.StatusOK {
		t.Fatal("oversized batch must be rejected")
	}
}

func repeat(s string, n int) string {
	var b bytes.Buffer
	for i := 0; i < n; i++ {
		if i > 0 {
			b.WriteString(",")
		}
		b.WriteString(s)
	}
	return b.String()
}