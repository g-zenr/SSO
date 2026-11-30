package httpx

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/g-zenr/SSO/internal/platform/apperr"
)

func TestCorrelationIDPropagates(t *testing.T) {
	h := CorrelationID(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := CorrelationFromContext(r.Context()); got == "" {
			t.Error("expected correlation id in context")
		}
	}))
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("X-Request-ID", "abc123")
	rw := httptest.NewRecorder()
	h.ServeHTTP(rw, req)
	if rw.Header().Get("X-Request-ID") != "abc123" {
		t.Fatalf("expected propagated id, got %q", rw.Header().Get("X-Request-ID"))
	}
}

func TestSecureHeadersSet(t *testing.T) {
	h := SecureHeaders(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	rw := httptest.NewRecorder()
	h.ServeHTTP(rw, httptest.NewRequest(http.MethodGet, "/", nil))
	if rw.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatal("missing nosniff")
	}
	if rw.Header().Get("X-Frame-Options") != "DENY" {
		t.Fatal("missing frame-options")
	}
}

func TestCORSAllowsListedOriginOnly(t *testing.T) {
	h := CORS([]string{"https://app.example"})(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	rw := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Origin", "https://evil.example")
	h.ServeHTTP(rw, req)
	if rw.Header().Get("Access-Control-Allow-Origin") != "" {
		t.Fatal("unlisted origin must not be allowed")
	}
	rw2 := httptest.NewRecorder()
	req2 := httptest.NewRequest(http.MethodGet, "/", nil)
	req2.Header.Set("Origin", "https://app.example")
	h.ServeHTTP(rw2, req2)
	if rw2.Header().Get("Access-Control-Allow-Origin") != "https://app.example" {
		t.Fatal("listed origin should be allowed")
	}
}

func TestWriteErrorHidesInternal(t *testing.T) {
	rw := httptest.NewRecorder()
	WriteError(rw, apperr.Internal("x").Wrap(nil, "secret internal detail"))
	body := rw.Body.String()
	if containsSecret(body) {
		t.Fatalf("internal detail leaked: %s", body)
	}
	if rw.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", rw.Code)
	}
}

func containsSecret(s string) bool {
	return (len(s) > 0 && (indexOf(s, "secret internal") >= 0))
}

func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}