// Package authz implements the authorization decision engine: RBAC + ABAC (OPA)
// + ReBAC. The engine is default-deny: any error, missing attribute, unknown
// action, or ambiguous result yields DENY with structured reason codes.
package authz

import (
	"context"
	"fmt"
	"time"
)

// Effect is the decision outcome.
type Effect string

const (
	Allow Effect = "allow"
	Deny  Effect = "deny"
)

// Request is the trusted authorization input assembled by the application.
// Client-supplied attributes are NEVER copied here; only server-resolved,
// trusted attributes are included.
type Request struct {
	TenantID     string
	Application  string
	SubjectID    string
	Action       string
	Resource     string
	ResourceID   string
	Attributes   map[string]any // trusted subject/resource/environment attributes
	Relationships map[string]any // trusted relationship facts
	Assurance    Assurance
	Now          time.Time
}

// Assurance carries authentication freshness/MFA evidence (trusted).
type Assurance struct {
	MFA          bool
	AuthTime     time.Time
	StepUpFresh  bool
}

// Obligation is an enforcement instruction returned to the caller.
type Obligation struct {
	Type   string `json:"type"`   // e.g. "field_mask", "collection_filter"
	Fields []string `json:"fields,omitempty"`
	Filter map[string]any `json:"filter,omitempty"`
}

// Decision is the engine result. Always includes reason codes and policy version.
type Decision struct {
	Effect        Effect      `json:"effect"`
	ReasonCodes   []string    `json:"reason_codes"`
	Obligations   []Obligation `json:"obligations"`
	PolicyVersion string      `json:"policy_version"`
	DecisionID    string      `json:"decision_id"`
}

// Allowed reports whether the decision permits access.
func (d Decision) Allowed() bool { return d.Effect == Allow }

// Engine evaluates authorization requests. Implementations must be default-deny.
type Engine interface {
	Evaluate(ctx context.Context, req Request) (Decision, error)
}

// Default-deny result used on any internal failure (ABAC-005, RES-001).
func deny(reason string) Decision {
	return Decision{
		Effect:      Deny,
		ReasonCodes: []string{reason},
	}
}

// Validate performs structural validation of a request before evaluation.
// Invalid requests never reach the policy engine and always deny.
func (r Request) Validate() error {
	if r.TenantID == "" {
		return fmt.Errorf("missing tenant")
	}
	if r.SubjectID == "" {
		return fmt.Errorf("missing subject")
	}
	if r.Action == "" {
		return fmt.Errorf("missing action")
	}
	if r.Resource == "" {
		return fmt.Errorf("missing resource")
	}
	return nil
}