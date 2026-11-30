// Package logging configures the structured slog logger with secret redaction.
package logging

import (
	"context"
	"log/slog"
	"os"
	"strings"
)

type ctxKey struct{}

// New builds a JSON slog logger. In development it is text for readability.
func New(dev bool) *slog.Logger {
	var h slog.Handler
	opts := &slog.HandlerOptions{Level: slog.LevelInfo}
	if dev {
		h = slog.NewTextHandler(os.Stdout, opts)
	} else {
		h = slog.NewJSONHandler(os.Stdout, opts)
	}
	return slog.New(&redactingHandler{Handler: h})
}

// WithContext stores a logger in the context.
func WithContext(ctx context.Context, l *slog.Logger) context.Context {
	return context.WithValue(ctx, ctxKey{}, l)
}

// FromContext retrieves a logger, or the default.
func FromContext(ctx context.Context) *slog.Logger {
	if l, ok := ctx.Value(ctxKey{}).(*slog.Logger); ok {
		return l
	}
	return slog.Default()
}

// redactingHandler drops attributes whose key looks secret and redacts values
// that look like bearer tokens or connection strings (AUD-002).
type redactingHandler struct{ slog.Handler }

var secretish = []string{"password", "secret", "token", "apikey", "api_key", "authorization", "cookie", "dsn", "connection"}

func (h *redactingHandler) Handle(ctx context.Context, r slog.Record) error {
	nr := slog.NewRecord(r.Time, r.Level, r.Message, r.PC)
	r.Attrs(func(a slog.Attr) bool {
		if isSecretKey(a.Key) {
			nr.AddAttrs(slog.String(a.Key, "REDACTED"))
			return true
		}
		nr.AddAttrs(redactValue(a))
		return true
	})
	return h.Handler.Handle(ctx, nr)
}

func (h *redactingHandler) WithAttrs(as []slog.Attr) slog.Handler {
	return &redactingHandler{Handler: h.Handler.WithAttrs(as)}
}

func (h *redactingHandler) WithGroup(name string) slog.Handler {
	return &redactingHandler{Handler: h.Handler.WithGroup(name)}
}

func isSecretKey(k string) bool {
	lk := strings.ToLower(k)
	for _, s := range secretish {
		if strings.Contains(lk, s) {
			return true
		}
	}
	return false
}

func redactValue(a slog.Attr) slog.Attr {
	if a.Value.Kind() != slog.KindString {
		return a
	}
	v := a.Value.String()
	if strings.Contains(strings.ToLower(v), "postgresql://") ||
		strings.Contains(strings.ToLower(v), "postgres://") ||
		strings.HasPrefix(strings.ToLower(v), "bearer ") {
		return slog.String(a.Key, "REDACTED")
	}
	return a
}