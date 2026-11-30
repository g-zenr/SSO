package authz

import (
	"context"
	_ "embed"
	"fmt"
	"sync"
	"time"

	"github.com/open-policy-agent/opa/v1/rego"
)

//go:embed policy.rego
var policyModule string

// OPAEngine evaluates decisions using embedded Rego (ABAC). It is safe for
// concurrent use. Any evaluation error yields DENY (ABAC-005).
type OPAEngine struct {
	prepared rego.PreparedEvalQuery
	mu       sync.RWMutex
}

// NewOPAEngine compiles the embedded policy. Compilation failure is fatal to
// construction (fail safe) rather than silently degrading.
func NewOPAEngine() (*OPAEngine, error) {
	pq, err := rego.New(
		rego.Query("data.sso.authz.decision"),
		rego.Module("sso_authz.rego", policyModule),
	).PrepareForEval(context.Background())
	if err != nil {
		return nil, fmt.Errorf("compile policy: %w", err)
	}
	return &OPAEngine{prepared: pq}, nil
}

// Evaluate runs the policy. Default-deny on any error or unexpected shape.
func (e *OPAEngine) Evaluate(ctx context.Context, req Request) (Decision, error) {
	if err := req.Validate(); err != nil {
		return deny("invalid_request"), nil
	}
	input := map[string]any{
		"tenant":        req.TenantID,
		"application":   req.Application,
		"subject":       req.SubjectID,
		"action":        req.Action,
		"resource":      req.Resource,
		"resource_id":   req.ResourceID,
		"attributes":    req.Attributes,
		"relationships": req.Relationships,
		"grants":        req.Attributes["grants"],
		"assurance": map[string]any{
			"mfa":           req.Assurance.MFA,
			"step_up_fresh": req.Assurance.StepUpFresh,
		},
		"time": req.Now.UTC().Format(time.RFC3339),
	}
	e.mu.RLock()
	pq := e.prepared
	e.mu.RUnlock()

	rs, err := pq.Eval(ctx, rego.EvalInput(input))
	if err != nil {
		return deny("policy_error"), nil // never surface ALLOW on failure
	}
	if len(rs) == 0 || len(rs[0].Expressions) == 0 {
		return deny("no_result"), nil
	}
	res, ok := rs[0].Expressions[0].Value.(map[string]any)
	if !ok {
		return deny("invalid_result"), nil
	}
	effect := Deny
	if s, _ := res["effect"].(string); s == "allow" {
		effect = Allow
	}
	rc := toStringSlice(res["reason_codes"])
	dec := Decision{
		Effect:        effect,
		ReasonCodes:   rc,
		PolicyVersion: "v1",
		Obligations:   parseObligations(res["obligations"]),
	}
	return dec, nil
}

func toStringSlice(v any) []string {
	arr, ok := v.([]any)
	if !ok {
		return nil
	}
	out := make([]string, 0, len(arr))
	for _, x := range arr {
		if s, ok := x.(string); ok {
			out = append(out, s)
		}
	}
	return out
}

func parseObligations(v any) []Obligation {
	arr, ok := v.([]any)
	if !ok {
		return nil
	}
	var out []Obligation
	for _, x := range arr {
		m, ok := x.(map[string]any)
		if !ok {
			continue
		}
		o := Obligation{Type: fmt.Sprint(m["type"])}
		o.Fields = toStringSlice(m["fields"])
		if f, ok := m["filter"].(map[string]any); ok {
			o.Filter = f
		}
		out = append(out, o)
	}
	return out
}