package policy

import (
	"fmt"
	"strings"
)

// Compile converts typed conditions into a reviewed Rego module. The generated
// policy is default-deny and only permits when all conditions hold. Tenant
// authors cannot inject raw Rego; values are embedded as JSON literals.
func Compile(conds []Condition) (string, error) {
	if err := validateConditions(conds); err != nil {
		return "", err
	}
	var b strings.Builder
	b.WriteString("package sso.tenant.policy\n\nimport rego.v1\n\n")
	b.WriteString("default allow := false\n\n")
	b.WriteString("allow if {\n")
	for i, c := range conds {
		b.WriteString(fmt.Sprintf("  %s\n", regoExpr(c, i)))
	}
	b.WriteString("}\n")
	return b.String(), nil
}

func regoExpr(c Condition, i int) string {
	val := regoLiteral(c.Value)
	switch c.Operator {
	case "eq":
		return fmt.Sprintf("input.%s == %s", c.Attribute, val)
	case "neq":
		return fmt.Sprintf("input.%s != %s", c.Attribute, val)
	case "in":
		return fmt.Sprintf("input.%s in %s", c.Attribute, val)
	case "exists":
		return fmt.Sprintf("input.%s", c.Attribute)
	default:
		return "false"
	}
}

func regoLiteral(v any) string {
	switch t := v.(type) {
	case string:
		return fmt.Sprintf("%q", t)
	case bool:
		return fmt.Sprintf("%t", t)
	case float64:
		return trimFloat(t)
	case int:
		return fmt.Sprintf("%d", t)
	case []any:
		parts := make([]string, len(t))
		for i, e := range t {
			parts[i] = regoLiteral(e)
		}
		return "[" + strings.Join(parts, ", ") + "]"
	default:
		return fmt.Sprintf("%q", fmt.Sprint(v))
	}
}

func trimFloat(f float64) string {
	s := fmt.Sprintf("%g", f)
	return s
}