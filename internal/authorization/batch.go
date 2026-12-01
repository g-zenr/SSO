package authz

import (
	"net/http"
	"time"

	"github.com/g-zenr/SSO/internal/platform/apperr"
	"github.com/g-zenr/SSO/internal/platform/httpx"
)

// AuthorizeBatch handles POST /api/v1/authorize/batch. Each item is evaluated
// independently and fail-closed; one invalid item never aborts the batch.
func (h *Handler) AuthorizeBatch(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Requests []authorizeRequest `json:"requests"`
	}
	if err := decodeJSON(r, &req); err != nil {
		httpx.WriteError(w, apperr.Validation("invalid request body"))
		return
	}
	if len(req.Requests) == 0 {
		httpx.WriteError(w, apperr.Validation("requests required"))
		return
	}
	if len(req.Requests) > 100 {
		httpx.WriteError(w, apperr.Validation("too many requests (max 100)"))
		return
	}
	out := make([]authorizeResponse, 0, len(req.Requests))
	for _, item := range req.Requests {
		d := Decision{Effect: Deny, ReasonCodes: []string{"invalid_request"}, PolicyVersion: "v1"}
		if item.TenantID != "" && item.SubjectID != "" && item.Action != "" && item.Resource != "" {
			engineReq := Request{
				TenantID: item.TenantID, Application: item.Application, SubjectID: item.SubjectID,
				Action: item.Action, Resource: item.Resource, ResourceID: item.ResourceID,
				Attributes: item.Attributes, Relationships: item.Relationships,
				Assurance: Assurance{MFA: item.MFA, StepUpFresh: item.StepUpFresh}, Now: time.Now(),
			}
			if res, err := h.engine.Evaluate(r.Context(), engineReq); err == nil {
				d = res
			} else {
				d = deny("policy_error")
			}
		}
		if d.DecisionID == "" {
			d.DecisionID = newDecisionID()
		}
		out = append(out, authorizeResponse{
			DecisionID: d.DecisionID, Effect: d.Effect, ReasonCodes: d.ReasonCodes,
			Obligations: d.Obligations, PolicyVersion: d.PolicyVersion,
		})
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"results": out})
}