// Package apperr provides structured, client-safe errors with stable codes.
package apperr

import (
	"errors"
	"fmt"
	"net/http"
)

// Error is a structured API error. The public message is safe to return to clients;
// internal detail is kept separate and never serialized.
type Error struct {
	Code       string // stable machine code, e.g. "validation_failed"
	HTTPStatus int
	Message    string // client-safe
	Internal   string // internal detail, never sent to clients
	Err        error  // wrapped cause, never sent to clients
}

func (e *Error) Error() string {
	if e.Internal != "" {
		return fmt.Sprintf("%s: %s: %s", e.Code, e.Message, e.Internal)
	}
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

func (e *Error) Unwrap() error { return e.Err }

// ClientPayload is the safe subset returned to clients.
type ClientPayload struct {
	Error string `json:"error"`
	Code  string `json:"code"`
}

// New builds an Error.
func New(code string, status int, message string) *Error {
	return &Error{Code: code, HTTPStatus: status, Message: message}
}

// Wrap attaches internal detail and a cause without exposing them to clients.
func (e *Error) Wrap(err error, internal string) *Error {
	e.Err = err
	if internal != "" {
		e.Internal = internal
	}
	return e
}

// Common constructors.
func Validation(msg string) *Error  { return New("validation_failed", http.StatusBadRequest, msg) }
func Unauthorized(msg string) *Error { return New("unauthorized", http.StatusUnauthorized, msg) }
func Forbidden(msg string) *Error   { return New("forbidden", http.StatusForbidden, msg) }
func NotFound(msg string) *Error    { return New("not_found", http.StatusNotFound, msg) }
func Conflict(msg string) *Error    { return New("conflict", http.StatusConflict, msg) }
func Internal(msg string) *Error    { return New("internal_error", http.StatusInternalServerError, "internal server error") }

// As extracts an *Error from any error chain.
func As(err error) (*Error, bool) {
	var e *Error
	if errors.As(err, &e) {
		return e, true
	}
	return nil, false
}