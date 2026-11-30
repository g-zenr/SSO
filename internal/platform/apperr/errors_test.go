package apperr

import (
	"errors"
	"net/http"
	"testing"
)

func TestAsExtractsError(t *testing.T) {
	orig := Validation("bad input")
	wrapped := errors.Join(errors.New("ctx"), orig)
	e, ok := As(wrapped)
	if !ok {
		t.Fatal("expected to extract *Error")
	}
	if e.Code != "validation_failed" || e.HTTPStatus != http.StatusBadRequest {
		t.Fatalf("unexpected error: %+v", e)
	}
}

func TestInternalHidesMessage(t *testing.T) {
	e := Internal("boom").Wrap(errors.New("db exploded"), "sensitive detail")
	if e.Message != "internal server error" {
		t.Fatalf("internal message must be generic, got %q", e.Message)
	}
	if e.Internal == "" {
		t.Fatal("expected internal detail to be retained")
	}
}

func TestClientPayloadShape(t *testing.T) {
	e := Forbidden("nope")
	p := ClientPayload{Error: e.Message, Code: e.Code}
	if p.Code != "forbidden" {
		t.Fatalf("unexpected payload %+v", p)
	}
}