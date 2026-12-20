// Package apperr holds the error kinds services return so handlers can map
// them to HTTP status codes without string matching.
package apperr

import "errors"

var (
	ErrNotFound  = errors.New("not found")
	ErrForbidden = errors.New("forbidden")
	ErrConflict  = errors.New("conflict")
)

// Invalid is a client mistake with a message safe to show (English, see AGENTS.md §3).
type Invalid struct{ Message string }

func (e *Invalid) Error() string { return e.Message }

func Invalidf(msg string) error { return &Invalid{Message: msg} }
