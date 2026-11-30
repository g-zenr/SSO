package server

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/g-zenr/SSO/internal/platform/config"
	"github.com/g-zenr/SSO/internal/platform/health"
)

func testConfig() config.Config {
	return config.Config{AppEnv: config.ModeTest, AllowedOrigins: []string{"http://localhost:5173"}}
}

func TestPingRoute(t *testing.T) {
	r := New(testConfig(), health.New())
	req := httptest.NewRequest(http.MethodGet, "/api/v1/ping", nil)
	rw := httptest.NewRecorder()
	r.ServeHTTP(rw, req)
	if rw.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rw.Code)
	}
}

func TestHealthLive(t *testing.T) {
	r := New(testConfig(), health.New())
	rw := httptest.NewRecorder()
	r.ServeHTTP(rw, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if rw.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rw.Code)
	}
}

func TestReadyFailsWhenDependencyDown(t *testing.T) {
	down := errors.New("down")
	h := health.New(health.Checker{Name: "db", Fn: func(ctx context.Context) error { return down }})
	r := New(testConfig(), h)
	rw := httptest.NewRecorder()
	r.ServeHTTP(rw, httptest.NewRequest(http.MethodGet, "/readyz", nil))
	if rw.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected 503, got %d", rw.Code)
	}
}

func TestReadyOKWhenDependenciesUp(t *testing.T) {
	h := health.New(health.Checker{Name: "db", Fn: func(ctx context.Context) error { return nil }})
	r := New(testConfig(), h)
	rw := httptest.NewRecorder()
	r.ServeHTTP(rw, httptest.NewRequest(http.MethodGet, "/readyz", nil))
	if rw.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rw.Code)
	}
}