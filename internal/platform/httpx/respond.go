package httpx

import (
	"encoding/json"
	"net/http"

	"github.com/g-zenr/SSO/internal/platform/apperr"
)

// WriteJSON writes v as JSON with the given status.
func WriteJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// WriteError writes a client-safe error payload. Internal detail is never exposed.
func WriteError(w http.ResponseWriter, err error) {
	if e, ok := apperr.As(err); ok {
		WriteJSON(w, e.HTTPStatus, apperr.ClientPayload{Error: e.Message, Code: e.Code})
		return
	}
	WriteJSON(w, http.StatusInternalServerError, apperr.ClientPayload{
		Error: "internal server error",
		Code:  "internal_error",
	})
}