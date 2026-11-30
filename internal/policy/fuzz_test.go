package policy

import (
	"testing"
)

// FuzzEvaluate ensures the evaluator never panics on arbitrary input and is
// default-safe (unknown operators / malformed attributes do not pass).
func FuzzEvaluate(f *testing.F) {
	f.Add("attributes.classification", "eq", "internal")
	f.Add("attributes.department", "in", "eng")
	f.Add("", "exists", "")
	f.Add("a.b.c", "neq", "x")
	for i := 0; i < 100; i++ {
		f.Add(fuzzString(i), fuzzOp(i), fuzzString(i*7))
	}
	f.Fuzz(func(t *testing.T, attr, op, val string) {
		conds := []Condition{{Attribute: attr, Operator: op, Value: val}}
		// Must not panic.
		_ = Evaluate(conds, map[string]any{"attributes": map[string]any{"classification": "internal"}})
		// Unknown operators must not grant.
		if op != "eq" && op != "neq" && op != "in" && op != "exists" {
			if Evaluate(conds, map[string]any{"attributes": map[string]any{"classification": "internal"}}) {
				t.Fatalf("unknown operator %q must not pass", op)
			}
		}
	})
}

func fuzzString(i int) string {
	chars := []string{"a", "b", ".", "", "x", "attributes", "classification"}
	return chars[i%len(chars)]
}

func fuzzOp(i int) string {
	ops := []string{"eq", "neq", "in", "exists", "drop", ""}
	return ops[i%len(ops)]
}