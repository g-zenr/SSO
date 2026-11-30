package policy

import "strings"

// Evaluate runs typed conditions against trusted attributes (pure Go, no Rego
// execution of tenant input). Used by the simulator and as a reference.
func Evaluate(conds []Condition, attrs map[string]any) bool {
	for _, c := range conds {
		if !evalOne(c, attrs) {
			return false
		}
	}
	return true
}

func evalOne(c Condition, attrs map[string]any) bool {
	val, exists := lookupAttr(attrs, c.Attribute)
	switch c.Operator {
	case "exists":
		return exists
	case "eq":
		return exists && equal(val, c.Value)
	case "neq":
		return !exists || !equal(val, c.Value)
	case "in":
		if !exists {
			return false
		}
		list, ok := c.Value.([]any)
		if !ok {
			return false
		}
		for _, e := range list {
			if equal(val, e) {
				return true
			}
		}
		return false
	default:
		return false
	}
}

// lookupAttr resolves a dotted path like "attributes.classification".
func lookupAttr(attrs map[string]any, path string) (any, bool) {
	parts := strings.Split(path, ".")
	var cur any = attrs
	for _, p := range parts {
		m, ok := cur.(map[string]any)
		if !ok {
			return nil, false
		}
		cur, ok = m[p]
		if !ok {
			return nil, false
		}
	}
	return cur, true
}

func equal(a, b any) bool {
	switch av := a.(type) {
	case string:
		bv, ok := b.(string)
		return ok && av == bv
	case bool:
		bv, ok := b.(bool)
		return ok && av == bv
	case float64:
		bv, ok := b.(float64)
		return ok && av == bv
	default:
		return false
	}
}