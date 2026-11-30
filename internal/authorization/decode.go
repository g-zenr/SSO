package authz

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
)

func decodeJSON(r *http.Request, v any) error {
	defer r.Body.Close()
	return json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(v)
}

func newDecisionID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return "dec_" + hex.EncodeToString(b)
}