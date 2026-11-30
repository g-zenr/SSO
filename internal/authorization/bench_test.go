package authz

import (
	"context"
	"testing"
	"time"
)

// BenchmarkOPAEval measures embedded OPA evaluation latency (target p95 <= 10ms).
func BenchmarkOPAEval(b *testing.B) {
	e, err := NewOPAEngine()
	if err != nil {
		b.Fatal(err)
	}
	req := Request{
		TenantID: "t1", SubjectID: "u1", Action: "document.read",
		Resource: "document", ResourceID: "d1",
		Attributes:    map[string]any{"classification": "internal"},
		Relationships: map[string]any{"resource_owner": "u1"},
		Assurance:     Assurance{MFA: true, StepUpFresh: true},
		Now:           time.Now(),
	}
	ctx := context.Background()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := e.Evaluate(ctx, req); err != nil {
			b.Fatal(err)
		}
	}
}