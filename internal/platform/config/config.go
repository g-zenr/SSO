// Package config loads and validates runtime configuration from the environment.
// It never logs secret values and fails safe when mandatory configuration is missing.
package config

import (
	"fmt"
	"os"
	"strings"
)

// Mode is the application run mode.
type Mode string

const (
	ModeDevelopment Mode = "development"
	ModeTest        Mode = "test"
	ModeProduction  Mode = "production"
)

// Config is the validated application configuration. Secret fields are tagged
// secret and must never be serialized or logged.
type Config struct {
	AppEnv       Mode
	AppBaseURL   string
	APIBaseURL   string
	AllowedOrigins []string

	// Supabase
	SupabaseProjectRef string
	SupabaseURL        string
	SupabasePublishableKey string // public; safe for browser
	SupabaseSecretKey  string `secret:"true"` // server only
	SupabaseAccessToken string `secret:"true"` // server/CI only

	// Database
	DatabaseURL        string `secret:"true"` // restricted runtime role
	MigrationDatabaseURL string `secret:"true"` // admin/migrations only
	DatabaseSSLRootCert string

	// OIDC
	OIDCIssuer       string
	OIDCClientID     string
	OIDCClientSecret string `secret:"true"`

	// Local dev
	SMTPHost string
	SMTPPort string
}

// Load reads configuration from the process environment (already loaded from an
// ignored .env.local by the caller) and validates it for the given mode.
func Load(getenv func(string) string) (Config, error) {
	cfg := Config{
		AppEnv:                 Mode(strings.TrimSpace(getenv("APP_ENV"))),
		AppBaseURL:             strings.TrimSpace(getenv("APP_BASE_URL")),
		APIBaseURL:             strings.TrimSpace(getenv("API_BASE_URL")),
		AllowedOrigins:         splitList(getenv("ALLOWED_ORIGINS")),
		SupabaseProjectRef:     strings.TrimSpace(getenv("SUPABASE_PROJECT_REF")),
		SupabaseURL:            strings.TrimSpace(getenv("SUPABASE_URL")),
		SupabasePublishableKey: strings.TrimSpace(getenv("SUPABASE_PUBLISHABLE_KEY")),
		SupabaseSecretKey:      strings.TrimSpace(getenv("SUPABASE_SECRET_KEY")),
		SupabaseAccessToken:    strings.TrimSpace(getenv("SUPABASE_ACCESS_TOKEN")),
		DatabaseURL:            strings.TrimSpace(getenv("DATABASE_URL")),
		MigrationDatabaseURL:   strings.TrimSpace(getenv("MIGRATION_DATABASE_URL")),
		DatabaseSSLRootCert:    strings.TrimSpace(getenv("DATABASE_SSL_ROOT_CERT")),
		OIDCIssuer:             strings.TrimSpace(getenv("OIDC_ISSUER")),
		OIDCClientID:           strings.TrimSpace(getenv("OIDC_CLIENT_ID")),
		OIDCClientSecret:       strings.TrimSpace(getenv("OIDC_CLIENT_SECRET")),
		SMTPHost:               strings.TrimSpace(getenv("SMTP_HOST")),
		SMTPPort:               strings.TrimSpace(getenv("SMTP_PORT")),
	}
	if cfg.AppEnv == "" {
		cfg.AppEnv = ModeDevelopment
	}
	if err := cfg.validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func (c Config) validate() error {
	switch c.AppEnv {
	case ModeDevelopment, ModeTest, ModeProduction:
	default:
		return fmt.Errorf("config: invalid APP_ENV %q", c.AppEnv)
	}
	// In production, mandatory secrets must be present (ENV-001: fail safe).
	if c.AppEnv == ModeProduction {
		required := map[string]string{
			"DATABASE_URL":         c.DatabaseURL,
			"SUPABASE_URL":         c.SupabaseURL,
			"SUPABASE_SECRET_KEY":  c.SupabaseSecretKey,
			"OIDC_ISSUER":          c.OIDCIssuer,
			"OIDC_CLIENT_ID":       c.OIDCClientID,
			"OIDC_CLIENT_SECRET":   c.OIDCClientSecret,
		}
		var missing []string
		for k, v := range required {
			if v == "" {
				missing = append(missing, k)
			}
		}
		if len(missing) > 0 {
			return fmt.Errorf("config: missing mandatory secrets for production: %s", strings.Join(missing, ", "))
		}
	}
	return nil
}

// IsProduction reports whether the config targets production.
func (c Config) IsProduction() bool { return c.AppEnv == ModeProduction }

// Redacted returns a secret-free summary for logging (never includes secret fields).
func (c Config) Redacted() map[string]string {
	return map[string]string{
		"app_env":            string(c.AppEnv),
		"app_base_url":       c.AppBaseURL,
		"api_base_url":       c.APIBaseURL,
		"allowed_origins":    strings.Join(c.AllowedOrigins, ","),
		"supabase_project":   c.SupabaseProjectRef,
		"supabase_url_set":   presence(c.SupabaseURL),
		"database_url_set":   presence(c.DatabaseURL),
		"oidc_issuer":        c.OIDCIssuer,
		"oidc_client_id":     c.OIDCClientID,
	}
}

func presence(v string) string {
	if v == "" {
		return "missing"
	}
	return "present"
}

func splitList(s string) []string {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if t := strings.TrimSpace(p); t != "" {
			out = append(out, t)
		}
	}
	return out
}

// LoadFromEnv is a convenience wrapper using os.Getenv.
func LoadFromEnv() (Config, error) { return Load(os.Getenv) }