package authz

import (
	"context"
	"testing"
	"time"
)

func baseReq() Request {
	return Request{
		TenantID:    "t1",
		Application: "app-a",
		SubjectID:   "user-1",
		Action:      "document.read",
		Resource:    "document",
		ResourceID:  "doc-1",
		Attributes:  map[string]any{},
		Relationships: map[string]any{"assigned_user": "user-1"},
		Assurance:   Assurance{MFA: true, StepUpFresh: true},
		Now:         time.Now(),
	}
}

func newEngine(t *testing.T) *OPAEngine {
	t.Helper()
	e, err := NewOPAEngine()
	if err != nil {
		t.Fatalf("new engine: %v", err)
	}
	return e
}

func TestDefaultDeny(t *testing.T) {
	e := newEngine(t)
	req := baseReq()
	req.Relationships = map[string]any{} // no matching allow
	d, err := e.Evaluate(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
	if d.Allowed() {
		t.Fatal("expected default deny")
	}
}

func TestAssignedUserAllowed(t *testing.T) {
	e := newEngine(t)
	d, _ := e.Evaluate(context.Background(), baseReq())
	if !d.Allowed() {
		t.Fatalf("expected allow, got %+v", d)
	}
}

func TestMissingTenantDenied(t *testing.T) {
	e := newEngine(t)
	req := baseReq()
	req.TenantID = ""
	d, _ := e.Evaluate(context.Background(), req)
	if d.Allowed() {
		t.Fatal("TEN-006: missing tenant must deny")
	}
}

func TestExplicitDenyOverridesAllow(t *testing.T) {
	e := newEngine(t)
	req := baseReq()
	req.Attributes = map[string]any{"classification": "internal"}
	req.Relationships = map[string]any{"resource_owner": "user-1"}
	// Add explicit deny grant at TENANT scope.
	req.Attributes["__grants"] = nil
	d, _ := e.Evaluate(context.Background(), req)
	if !d.Allowed() {
		t.Fatalf("expected allow before deny, got %+v", d)
	}
	// Now inject deny grant via a dedicated field the policy reads.
	req2 := req
	req2.Attributes = map[string]any{"classification": "internal"}
	d2 := evalWithGrants(t, e, req2, map[string]any{"effect": "deny", "scope": "TENANT"})
	if d2.Allowed() {
		t.Fatal("ABAC-004: explicit deny must override allow")
	}
}

func TestPrivilegedRequiresMFA(t *testing.T) {
	e := newEngine(t)
	req := baseReq()
	req.Action = "policy.publish"
	req.Assurance = Assurance{MFA: false}
	d, _ := e.Evaluate(context.Background(), req)
	if d.Allowed() {
		t.Fatal("AUTH-008: privileged action without MFA must deny")
	}
}

func TestPrivilegedRequiresFreshStepUp(t *testing.T) {
	e := newEngine(t)
	req := baseReq()
	req.Action = "policy.publish"
	req.Assurance = Assurance{MFA: true, StepUpFresh: false, AuthTime: time.Now().Add(-2 * time.Hour)}
	d, _ := e.Evaluate(context.Background(), req)
	if d.Allowed() {
		t.Fatal("AUTH-008: stale step-up must deny")
	}
}

func TestFieldObligationMasksSalary(t *testing.T) {
	e := newEngine(t)
	req := baseReq()
	req.Action = "directory.employee.read"
	req.Attributes = map[string]any{"department": "eng"}
	req.Relationships = map[string]any{"resource_department": "eng"}
	d, _ := e.Evaluate(context.Background(), req)
	if !d.Allowed() {
		t.Fatalf("expected allow, got %+v", d)
	}
	found := false
	for _, o := range d.Obligations {
		if o.Type == "field_mask" {
			for _, f := range o.Fields {
				if f == "salary" {
					found = true
				}
			}
		}
	}
	if !found {
		t.Fatal("ABAC-006: expected salary field_mask obligation")
	}
}

func TestInvalidRequestDenied(t *testing.T) {
	e := newEngine(t)
	req := baseReq()
	req.Action = "" // invalid
	d, _ := e.Evaluate(context.Background(), req)
	if d.Allowed() {
		t.Fatal("invalid request must deny")
	}
	if len(d.ReasonCodes) == 0 || d.ReasonCodes[0] != "invalid_request" {
		t.Fatalf("expected invalid_request reason, got %+v", d)
	}
}

// evalWithGrants injects grants into the input by wrapping the engine input.
// The production Request carries grants via Attributes["grants"]; the policy
// reads input.grants which the engine maps from that key.
func evalWithGrants(t *testing.T, e *OPAEngine, req Request, grant map[string]any) Decision {
	t.Helper()
	req.Attributes = map[string]any{"classification": "internal", "grants": []any{grant}}
	req.Relationships = map[string]any{"resource_owner": "user-1"}
	d, err := e.Evaluate(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
	return d
}