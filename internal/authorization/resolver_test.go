package authz

import (
	"context"
	"errors"
	"testing"
	"time"
)

type fakeResolver struct {
	resolved ResolvedPrincipal
	err      error
}

func (f fakeResolver) Resolve(ctx context.Context, tenantID, subjectID, rt, rid string) (ResolvedPrincipal, error) {
	return f.resolved, f.err
}

func baseEngine(t *testing.T) *OPAEngine {
	t.Helper()
	e, err := NewOPAEngine()
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func TestSpoofedAttributesIgnored(t *testing.T) {
	// Resolver says the subject is NOT an owner; client tries to spoof ownership.
	resolver := fakeResolver{resolved: ResolvedPrincipal{
		Attributes:    map[string]any{"classification": "public"},
		Relationships: map[string]any{"resource_owner": "someone-else"},
	}}
	eng := NewResolvingEngine(baseEngine(t), resolver)
	req := Request{
		TenantID: "t1", SubjectID: "u1", Action: "document.read", Resource: "document", ResourceID: "d1",
		// Spoofed client attributes that must be ignored:
		Attributes:    map[string]any{"classification": "internal"},
		Relationships: map[string]any{"resource_owner": "u1"},
		Assurance:     Assurance{MFA: true, StepUpFresh: true}, Now: time.Now(),
	}
	d, err := eng.Evaluate(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
	if d.Allowed() {
		t.Fatal("ABAC-003: spoofed attributes must not grant access")
	}
}

func TestTrustedAttributesPermit(t *testing.T) {
	resolver := fakeResolver{resolved: ResolvedPrincipal{
		Attributes:    map[string]any{"classification": "internal"},
		Relationships: map[string]any{"resource_owner": "u1"},
	}}
	eng := NewResolvingEngine(baseEngine(t), resolver)
	req := Request{
		TenantID: "t1", SubjectID: "u1", Action: "document.read", Resource: "document", ResourceID: "d1",
		Assurance: Assurance{MFA: true, StepUpFresh: true}, Now: time.Now(),
	}
	d, _ := eng.Evaluate(context.Background(), req)
	if !d.Allowed() {
		t.Fatalf("trusted attributes should permit, got %+v", d)
	}
}

func TestResolutionFailureDenies(t *testing.T) {
	resolver := fakeResolver{err: errors.New("db down")}
	eng := NewResolvingEngine(baseEngine(t), resolver)
	req := Request{TenantID: "t1", SubjectID: "u1", Action: "document.read", Resource: "document", Now: time.Now()}
	d, _ := eng.Evaluate(context.Background(), req)
	if d.Allowed() {
		t.Fatal("RES-001: resolution failure must deny")
	}
	if len(d.ReasonCodes) == 0 || d.ReasonCodes[0] != "resolution_error" {
		t.Fatalf("expected resolution_error, got %+v", d)
	}
}

func TestResolvedDenyGrantOverrides(t *testing.T) {
	resolver := fakeResolver{resolved: ResolvedPrincipal{
		Attributes:    map[string]any{"classification": "internal"},
		Relationships: map[string]any{"resource_owner": "u1"},
		Grants:        []ResolvedGrant{{PermissionKey: "document.read", Effect: "deny", Scope: "TENANT"}},
	}}
	eng := NewResolvingEngine(baseEngine(t), resolver)
	req := Request{TenantID: "t1", SubjectID: "u1", Action: "document.read", Resource: "document", ResourceID: "d1", Now: time.Now()}
	d, _ := eng.Evaluate(context.Background(), req)
	if d.Allowed() {
		t.Fatal("ABAC-004: resolved deny grant must override allow")
	}
}