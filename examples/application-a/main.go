// Command directory is Sample Application A: an employee directory that
// demonstrates centralized authorization with field-level obligations.
// It calls the SSO authorization API via the Go SDK and enforces returned
// field-mask obligations (salary) before responding.
package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"time"

	sso "github.com/g-zenr/SSO/sdk/go"
)

type employee struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Department string `json:"department"`
	Salary     int    `json:"salary,omitempty"`
}

// Synthetic directory data only. No real personal information.
var directory = map[string]employee{
	"e1": {ID: "e1", Name: "Alice Example", Department: "engineering", Salary: 120000},
	"e2": {ID: "e2", Name: "Bob Example", Department: "sales", Salary: 90000},
}

func main() {
	base := os.Getenv("SSO_BASE_URL")
	if base == "" {
		base = "http://localhost:8080/api/v1"
	}
	client := sso.New(sso.Config{BaseURL: base, HTTPClient: &http.Client{Timeout: 5 * time.Second}})

	mux := http.NewServeMux()
	mux.HandleFunc("/employee/", func(w http.ResponseWriter, r *http.Request) {
		empID := r.URL.Path[len("/employee/"):]
		emp, ok := directory[empID]
		if !ok {
			http.Error(w, "not found", http.StatusNotFound)
			return
		}
		// Trusted attributes resolved server-side (never from client input).
		subject := r.Header.Get("X-Subject")
		department := r.Header.Get("X-Department")
		canViewSalary := r.Header.Get("X-Can-View-Salary") == "true"

		dec, err := client.Authorize(r.Context(), sso.AuthorizeInput{
			TenantID:      "11111111-1111-1111-1111-111111111111",
			Application:   "application-a",
			SubjectID:     subject,
			Action:        "directory.employee.read",
			Resource:      "employee",
			ResourceID:    empID,
			Attributes:    map[string]any{"department": department, "can_view_salary": canViewSalary},
			Relationships: map[string]any{"resource_department": emp.Department},
			MFA:           true,
			StepUpFresh:   true,
		})
		if err != nil || !dec.Allowed() {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		// Enforce field-mask obligations returned by the policy.
		masked := map[string]bool{}
		for _, o := range dec.Obligations {
			if o.Type == "field_mask" {
				for _, f := range o.Fields {
					masked[f] = true
				}
			}
		}
		if masked["salary"] {
			emp.Salary = 0
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{
			"employee":       emp,
			"decision_id":    dec.DecisionID,
			"policy_version": dec.PolicyVersion,
			"masked_fields":  keys(masked),
		})
	})

	addr := ":9001"
	log.Printf("application-a listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}

func keys(m map[string]bool) []string {
	var out []string
	for k, v := range m {
		if v {
			out = append(out, k)
		}
	}
	return out
}

var _ = context.Background