// Command documents is Sample Application B: a document/task manager that
// demonstrates resource-ownership and assigned-user authorization with
// application-specific permissions and cross-application token isolation.
package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"time"

	sso "github.com/g-zenr/SSO/sdk/go"
)

type document struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	OwnerID  string `json:"owner_id"`
	Assigned string `json:"assigned_user"`
}

// Synthetic documents only.
var documents = map[string]document{
	"d1": {ID: "d1", Title: "Q1 Plan", OwnerID: "owner-1", Assigned: "user-2"},
	"d2": {ID: "d2", Title: "Secret", OwnerID: "owner-9", Assigned: "user-9"},
}

func main() {
	base := os.Getenv("SSO_BASE_URL")
	if base == "" {
		base = "http://localhost:8080/api/v1"
	}
	client := sso.New(sso.Config{BaseURL: base, HTTPClient: &http.Client{Timeout: 5 * time.Second}})

	mux := http.NewServeMux()
	mux.HandleFunc("/documents/", func(w http.ResponseWriter, r *http.Request) {
		docID := r.URL.Path[len("/documents/"):]
		doc, ok := documents[docID]
		if !ok {
			http.Error(w, "not found", http.StatusNotFound)
			return
		}
		subject := r.Header.Get("X-Subject")
		// Application B requires its own client binding; tokens for other apps
		// are rejected by the authorization layer (cross-app isolation).
		dec, err := client.Authorize(r.Context(), sso.AuthorizeInput{
			TenantID:    "11111111-1111-1111-1111-111111111111",
			Application: "application-b",
			SubjectID:   subject,
			Action:      "document.read",
			Resource:    "document",
			ResourceID:  docID,
			Attributes:  map[string]any{"classification": "internal"},
			Relationships: map[string]any{
				"resource_owner": doc.OwnerID,
				"assigned_user":  doc.Assigned,
			},
			MFA: true, StepUpFresh: true,
		})
		if err != nil || !dec.Allowed() {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{
			"document":    doc,
			"decision_id": dec.DecisionID,
		})
	})

	addr := ":9002"
	log.Printf("application-b listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}