package logging

import (
	"bytes"
	"context"
	"log/slog"
	"strings"
	"testing"
)

func TestRedactingHandlerDropsSecrets(t *testing.T) {
	var buf bytes.Buffer
	h := &redactingHandler{Handler: slog.NewJSONHandler(&buf, nil)}
	l := slog.New(h)
	l.Info("event",
		slog.String("password", "hunter2"),
		slog.String("api_key", "sk-xyz"),
		slog.String("authorization", "Bearer abc"),
		slog.String("database_url", "postgresql://u:p@h/db"),
		slog.String("safe", "visible"),
	)
	out := buf.String()
	for _, bad := range []string{"hunter2", "sk-xyz", "Bearer abc", "postgresql://"} {
		if strings.Contains(out, bad) {
			t.Fatalf("log leaked %q: %s", bad, out)
		}
	}
	if !strings.Contains(out, "REDACTED") {
		t.Fatalf("expected REDACTED markers: %s", out)
	}
	if !strings.Contains(out, "visible") {
		t.Fatalf("expected safe value present: %s", out)
	}
}

func TestContextLogger(t *testing.T) {
	l := slog.New(slog.NewTextHandler(&bytes.Buffer{}, nil))
	ctx := WithContext(context.Background(), l)
	if FromContext(ctx) != l {
		t.Fatal("expected logger from context")
	}
}