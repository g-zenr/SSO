package authz

import (
	"net/http"
	"time"

	"github.com/g-zenr/SSO/internal/platform/apperr"
	"github.com/g-zenr/SSO/internal/platform/httpx"
)

// Handler exposes the authorization decision API.
type Handler struct {
	engine Engine
}

// NewHandler builds an authorization HTTP handler.
func NewHandler(e Engine) *Handler { return &Handler{engine: e} }

type authorizeRequest struct {
	TenantID     string         `json:"tenant_id"`
	Application  string         `json:"application"`
	SubjectID    string         `json:"subject_id"`
	Action       string         `json:"action"`
	Resource     string         `json:"resource"`
	ResourceID   string         `json:"resource_id"`
	Attributes   map[string]any `json:"attributes"`
	Relationships map[string]any `json:"relationships"`
	MFA          bool           `json:"mfa"`
	StepUpFresh  bool           `json:"step_up_fresh"`
}

type authorizeResponse struct {
	DecisionID    string       `json:"decision_id"`
	Effect        Effect       `json:"effect"`
	ReasonCodes   []string     `json:"reason_codes"`
	Obligations   []Obligation `json:"obligations"`
	PolicyVersion string       `json:"policy_version"`
}

// Authorize handles POST /api/v1/authorize. It is default-deny: any decode or
// validation failure returns a deny decision (never an implicit allow).
func (h *Handler) Authorize(w http.ResponseWriter, r *http.Request) {
	var req authorizeRequest
	if err := decodeJSON(r, &req); err != nil {
		httpx.WriteError(w, apperr.Validation("invalid request body"))
		return
	}
	d := Decision{Effect: Deny, ReasonCodes: []string{"invalid_request"}, PolicyVersion: "v1"}
	if req.TenantID != "" && req.SubjectID != "" && req.Action != "" && req.Resource != "" {
		engineReq := Request{
			TenantID:      req.TenantID,
			Application:   req.Application,
			SubjectID:     req.SubjectID,
			Action:        req.Action,
			Resource:      req.Resource,
			ResourceID:    req.ResourceID,
			Attributes:    req.Attributes,
			Relationships: req.Relationships,
			Assurance:     Assurance{MFA: req.MFA, StepUpFresh: req.StepUpFresh},
			Now:           time.Now(),
		}
		if out, err := h.engine.Evaluate(r.Context(), engineReq); err == nil {
			d = out
		} else {
			d = deny("policy_error")
		}
	}
	if d.DecisionID == "" {
		d.DecisionID = newDecisionID()
	}
	httpx.WriteJSON(w, http.StatusOK, authorizeResponse{
		DecisionID:    d.DecisionID,
		Effect:        d.Effect,
		ReasonCodes:   d.ReasonCodes,
		Obligations:   d.Obligations,
		PolicyVersion: d.PolicyVersion,
	})
}