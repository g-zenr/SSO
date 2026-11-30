// Package sso provides the official Go SDK for the SSO platform.
// It offers typed authorization decision clients with safe error handling and
// timeouts. Service credentials must NEVER be embedded in browser code.
package sso

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// Config configures the SDK client.
type Config struct {
	BaseURL    string
	HTTPClient *http.Client
}

// Client is the SSO authorization client.
type Client struct {
	baseURL string
	http    *http.Client
}

// New builds a client with a bounded default timeout.
func New(cfg Config) *Client {
	hc := cfg.HTTPClient
	if hc == nil {
		hc = &http.Client{Timeout: 10 * time.Second}
	}
	return &Client{baseURL: cfg.BaseURL, http: hc}
}

// AuthorizeInput is the request to the authorization API.
type AuthorizeInput struct {
	TenantID      string
	Application   string
	SubjectID     string
	Action        string
	Resource      string
	ResourceID    string
	Attributes    map[string]any
	Relationships map[string]any
	MFA           bool
	StepUpFresh   bool
}

// Obligation is an enforcement instruction (e.g. field masking).
type Obligation struct {
	Type   string         `json:"type"`
	Fields []string       `json:"fields,omitempty"`
	Filter map[string]any `json:"filter,omitempty"`
}

// Decision is the authorization result.
type Decision struct {
	DecisionID    string       `json:"decision_id"`
	Effect        string       `json:"effect"`
	ReasonCodes   []string     `json:"reason_codes"`
	Obligations   []Obligation `json:"obligations"`
	PolicyVersion string       `json:"policy_version"`
}

// Allowed reports whether access is permitted.
func (d Decision) Allowed() bool { return d.Effect == "allow" }

type wireRequest struct {
	TenantID      string         `json:"tenant_id"`
	Application   string         `json:"application"`
	SubjectID     string         `json:"subject_id"`
	Action        string         `json:"action"`
	Resource      string         `json:"resource"`
	ResourceID    string         `json:"resource_id"`
	Attributes    map[string]any `json:"attributes"`
	Relationships map[string]any `json:"relationships"`
	MFA           bool           `json:"mfa"`
	StepUpFresh   bool           `json:"step_up_fresh"`
}

// Authorize calls the authorization API. On transport/parse failure it returns a
// safe deny decision and an error; callers must treat errors as deny (RES-001).
func (c *Client) Authorize(ctx context.Context, in AuthorizeInput) (Decision, error) {
	body, _ := json.Marshal(wireRequest{
		TenantID: in.TenantID, Application: in.Application, SubjectID: in.SubjectID,
		Action: in.Action, Resource: in.Resource, ResourceID: in.ResourceID,
		Attributes: in.Attributes, Relationships: in.Relationships,
		MFA: in.MFA, StepUpFresh: in.StepUpFresh,
	})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/authorize", bytes.NewReader(body))
	if err != nil {
		return Decision{Effect: "deny", ReasonCodes: []string{"client_error"}}, err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.http.Do(req)
	if err != nil {
		return Decision{Effect: "deny", ReasonCodes: []string{"transport_error"}}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return Decision{Effect: "deny", ReasonCodes: []string{fmt.Sprintf("http_%d", resp.StatusCode)}},
			fmt.Errorf("sso: authorize status %d", resp.StatusCode)
	}
	var d Decision
	if err := json.NewDecoder(resp.Body).Decode(&d); err != nil {
		return Decision{Effect: "deny", ReasonCodes: []string{"parse_error"}}, err
	}
	return d, nil
}