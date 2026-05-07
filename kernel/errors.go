package kernel

import (
	"errors"
	"fmt"
	"net/http"
)

// ErrFailed is the sentinel returned when a [Result] is constructed with
// a nil error. Use [errors.Is] for comparison.
var ErrFailed = errors.New("firefly: failed")

// FireflyError is the canonical typed error of the framework. Mirrors
// the Java FireflyException and the .NET FireflyException types: every
// error carries a stable Code (also used as the RFC 7807 Type),
// human Title, HTTP Status, optional Detail, and structured Fields.
//
// Errors wrap a Cause via the standard [errors.Unwrap] chain.
type FireflyError struct {
	Code   string
	Title  string
	Status int
	Detail string
	Fields map[string]any
	Cause  error
}

// Error renders the error as "code: detail" — or just the title when
// Detail is empty.
func (e *FireflyError) Error() string {
	if e.Detail != "" {
		return fmt.Sprintf("%s: %s", e.Code, e.Detail)
	}
	return fmt.Sprintf("%s: %s", e.Code, e.Title)
}

// Unwrap returns the underlying cause for [errors.Is] / [errors.As].
func (e *FireflyError) Unwrap() error { return e.Cause }

// WithField sets an extension field and returns the receiver.
func (e *FireflyError) WithField(key string, value any) *FireflyError {
	if e.Fields == nil {
		e.Fields = make(map[string]any)
	}
	e.Fields[key] = value
	return e
}

// WithCause attaches an underlying cause and returns the receiver.
func (e *FireflyError) WithCause(cause error) *FireflyError {
	e.Cause = cause
	return e
}

// ToProblem renders the error as an RFC 7807 [ProblemDetail].
func (e *FireflyError) ToProblem() *ProblemDetail {
	pd := NewProblem(e.Code, e.Title, e.Status, e.Detail)
	for k, v := range e.Fields {
		pd.With(k, v)
	}
	return pd
}

// AsProblem returns the [ProblemDetail] view of any error: a *FireflyError
// renders directly; any other error becomes a generic 500 Internal.
func AsProblem(err error) *ProblemDetail {
	var fe *FireflyError
	if errors.As(err, &fe) {
		return fe.ToProblem()
	}
	return ProblemInternal(err.Error())
}

// Standard error constructors — wire-compatible with the Java firefly-common
// exception family and the .NET FireflyFramework.Kernel exception family.

// NewBadRequest returns a 400 FireflyError.
func NewBadRequest(detail string) *FireflyError {
	return &FireflyError{Code: TypeBadRequest, Title: "Bad Request", Status: http.StatusBadRequest, Detail: detail}
}

// NewUnauthorized returns a 401 FireflyError.
func NewUnauthorized(detail string) *FireflyError {
	return &FireflyError{Code: TypeUnauthorized, Title: "Unauthorized", Status: http.StatusUnauthorized, Detail: detail}
}

// NewForbidden returns a 403 FireflyError.
func NewForbidden(detail string) *FireflyError {
	return &FireflyError{Code: TypeForbidden, Title: "Forbidden", Status: http.StatusForbidden, Detail: detail}
}

// NewNotFound returns a 404 FireflyError.
func NewNotFound(detail string) *FireflyError {
	return &FireflyError{Code: TypeNotFound, Title: "Not Found", Status: http.StatusNotFound, Detail: detail}
}

// NewConflict returns a 409 FireflyError.
func NewConflict(detail string) *FireflyError {
	return &FireflyError{Code: TypeConflict, Title: "Conflict", Status: http.StatusConflict, Detail: detail}
}

// NewValidation returns a 422 FireflyError tagged for validation failures.
func NewValidation(detail string) *FireflyError {
	return &FireflyError{Code: TypeValidation, Title: "Validation Failed", Status: http.StatusUnprocessableEntity, Detail: detail}
}

// NewRateLimited returns a 429 FireflyError.
func NewRateLimited(detail string) *FireflyError {
	return &FireflyError{Code: TypeRateLimited, Title: "Too Many Requests", Status: http.StatusTooManyRequests, Detail: detail}
}

// NewInternal returns a 500 FireflyError.
func NewInternal(detail string) *FireflyError {
	return &FireflyError{Code: TypeInternal, Title: "Internal Server Error", Status: http.StatusInternalServerError, Detail: detail}
}

// NewIdempotencyConflict returns a 409 FireflyError tagged for idempotency conflicts.
func NewIdempotencyConflict(detail string) *FireflyError {
	return &FireflyError{Code: TypeIdempotency, Title: "Idempotency Conflict", Status: http.StatusConflict, Detail: detail}
}

// IsFirefly reports whether err is (or wraps) a *FireflyError.
func IsFirefly(err error) bool {
	var fe *FireflyError
	return errors.As(err, &fe)
}

// StatusOf returns the HTTP status code of the underlying FireflyError,
// or 500 for any other error type.
func StatusOf(err error) int {
	var fe *FireflyError
	if errors.As(err, &fe) {
		return fe.Status
	}
	return http.StatusInternalServerError
}
