# Package sso.authz — default-deny authorization policy.
# Platform guardrails are immutable and evaluated before any allow.
# Explicit deny always overrides allow (ABAC-004).

package sso.authz

import rego.v1

# Default decision is DENY.
default decision := {
	"effect": "deny",
	"reason_codes": ["default_deny"],
	"obligations": [],
}

# A request is allowed only if no guardrail/deny fires AND an allow rule matches.
decision := d if {
	not guardrail_denied
	not explicit_denied
	some allow in allow_reasons
	d := {
		"effect": "allow",
		"reason_codes": array.concat(["allowed"], [allow.reason]),
		"obligations": allow.obligations,
	}
}

# ---- Immutable guardrails (cannot be weakened by tenant policies) ----------

guardrail_denied if {
	# Missing tenant context is never allowed (TEN-006).
	not input.tenant
}

guardrail_denied if {
	# Privileged actions require MFA (AUTH-008).
	privileged_action
	not input.assurance.mfa
}

guardrail_denied if {
	# Privileged actions additionally require fresh step-up.
	privileged_action
	input.assurance.mfa
	not input.assurance.step_up_fresh
}

privileged_action if {
	some a in ["tenant.admin.write", "policy.publish", "role.assign"]
	a == input.action
}

# ---- Explicit deny precedence (ABAC-004) -----------------------------------

explicit_denied if {
	some g in input.grants
	g.effect == "deny"
	grant_matches(g)
}

grant_matches(g) if g.scope == "TENANT"

grant_matches(g) if {
	g.scope == "RESOURCE"
	g.scope_ref == input.resource_id
}

# ---- Allow rules -----------------------------------------------------------

# ABAC-001: trusted condition match permits access (owner of internal resource).
allow_reasons := [{"reason": "abac_match", "obligations": field_obligations}] if {
	input.attributes.classification == "internal"
	input.relationships.resource_owner == input.subject
}

# Department-scoped directory read with field obligations (ABAC-006).
allow_reasons := [{"reason": "department_scope", "obligations": field_obligations}] if {
	input.action == "directory.employee.read"
	input.attributes.department == input.relationships.resource_department
}

# Assigned-user document access (ReBAC).
allow_reasons := [{"reason": "assigned", "obligations": []}] if {
	input.action == "document.read"
	input.relationships.assigned_user == input.subject
}

# ---- Field-level obligations (ABAC-006) ------------------------------------

# Salary is masked unless the subject is explicitly trusted to view it.
field_obligations := [{"type": "field_mask", "fields": ["salary"]}] if {
	input.action == "directory.employee.read"
	not input.attributes.can_view_salary
}

field_obligations := [] if {
	not input.action == "directory.employee.read"
}

field_obligations := [] if {
	input.action == "directory.employee.read"
	input.attributes.can_view_salary
}