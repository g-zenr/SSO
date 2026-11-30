package config

import (
	"strings"
	"testing"
)

func envMap(m map[string]string) func(string) string {
	return func(k string) string { return m[k] }
}

func TestLoadDefaultsToDevelopment(t *testing.T) {
	cfg, err := Load(envMap(map[string]string{}))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.AppEnv != ModeDevelopment {
		t.Fatalf("expected development, got %q", cfg.AppEnv)
	}
}

func TestLoadInvalidEnv(t *testing.T) {
	_, err := Load(envMap(map[string]string{"APP_ENV": "staging"}))
	if err == nil {
		t.Fatal("expected error for invalid APP_ENV")
	}
}

func TestProductionRequiresSecrets(t *testing.T) {
	// ENV-001: missing mandatory secrets must fail safe in production.
	_, err := Load(envMap(map[string]string{"APP_ENV": "production"}))
	if err == nil {
		t.Fatal("expected production to fail without mandatory secrets")
	}
	if !strings.Contains(err.Error(), "missing mandatory secrets") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestProductionSucceedsWithSecrets(t *testing.T) {
	cfg, err := Load(envMap(map[string]string{
		"APP_ENV":             "production",
		"DATABASE_URL":        "postgresql://x/y",
		"SUPABASE_URL":        "https://x.supabase.co",
		"SUPABASE_SECRET_KEY": "s",
		"OIDC_ISSUER":         "https://x",
		"OIDC_CLIENT_ID":      "id",
		"OIDC_CLIENT_SECRET":  "sec",
	}))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !cfg.IsProduction() {
		t.Fatal("expected production mode")
	}
}

func TestRedactedNeverLeaksSecrets(t *testing.T) {
	cfg, _ := Load(envMap(map[string]string{
		"DATABASE_URL":        "postgresql://user:supersecret@host/db",
		"SUPABASE_SECRET_KEY": "sk-secret-value",
		"OIDC_CLIENT_SECRET":  "client-secret",
	}))
	r := cfg.Redacted()
	for k, v := range r {
		if strings.Contains(v, "supersecret") || strings.Contains(v, "sk-secret") || strings.Contains(v, "client-secret") {
			t.Fatalf("redacted map leaked secret in %q", k)
		}
	}
	if r["database_url_set"] != "present" {
		t.Fatalf("expected database_url_set=present, got %q", r["database_url_set"])
	}
}

func TestSplitList(t *testing.T) {
	got := splitList(" a , b ,, c ")
	want := []string{"a", "b", "c"}
	if len(got) != len(want) {
		t.Fatalf("got %v want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got %v want %v", got, want)
		}
	}
}