package kernel

import (
	"encoding/json"
	"net/http"
)

// ProblemDetail is an RFC 7807 application/problem+json object.
//
// Wire-compatible with the Java firefly-common ErrorEnvelope and the
// .NET FireflyFramework.Kernel ProblemDetail — the same field names,
// same JSON shape, same default Type URIs.
type ProblemDetail struct {
	Type     string `json:"type,omitempty"`
	Title    string `json:"title,omitempty"`
	Status   int    `json:"status,omitempty"`
	Detail   string `json:"detail,omitempty"`
	Instance string `json:"instance,omitempty"`

	// Extensions hold RFC 7807 §3.2 extension members. They are flattened
	// into the JSON object alongside the standard members.
	Extensions map[string]any `json:"-"`
}

// ProblemContentType is the IANA media type for application/problem+json.
const ProblemContentType = "application/problem+json"

// NewProblem builds a ProblemDetail with the standard members set.
func NewProblem(typ, title string, status int, detail string) *ProblemDetail {
	return &ProblemDetail{Type: typ, Title: title, Status: status, Detail: detail}
}

// WithInstance returns a copy with Instance set to the given URI reference.
func (p *ProblemDetail) WithInstance(instance string) *ProblemDetail {
	cp := *p
	cp.Instance = instance
	return &cp
}

// With sets an extension member and returns the receiver.
func (p *ProblemDetail) With(key string, value any) *ProblemDetail {
	if p.Extensions == nil {
		p.Extensions = make(map[string]any)
	}
	p.Extensions[key] = value
	return p
}

// MarshalJSON flattens Extensions alongside the standard members.
func (p *ProblemDetail) MarshalJSON() ([]byte, error) {
	out := make(map[string]any, 5+len(p.Extensions))
	if p.Type != "" {
		out["type"] = p.Type
	}
	if p.Title != "" {
		out["title"] = p.Title
	}
	if p.Status != 0 {
		out["status"] = p.Status
	}
	if p.Detail != "" {
		out["detail"] = p.Detail
	}
	if p.Instance != "" {
		out["instance"] = p.Instance
	}
	for k, v := range p.Extensions {
		// Standard members win on collision (RFC 7807 §3.2).
		if _, exists := out[k]; !exists {
			out[k] = v
		}
	}
	return json.Marshal(out)
}

// UnmarshalJSON pulls out the standard members and stores the rest in Extensions.
func (p *ProblemDetail) UnmarshalJSON(data []byte) error {
	raw := map[string]any{}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	if v, ok := raw["type"].(string); ok {
		p.Type = v
		delete(raw, "type")
	}
	if v, ok := raw["title"].(string); ok {
		p.Title = v
		delete(raw, "title")
	}
	if v, ok := raw["status"].(float64); ok {
		p.Status = int(v)
		delete(raw, "status")
	}
	if v, ok := raw["detail"].(string); ok {
		p.Detail = v
		delete(raw, "detail")
	}
	if v, ok := raw["instance"].(string); ok {
		p.Instance = v
		delete(raw, "instance")
	}
	if len(raw) > 0 {
		p.Extensions = raw
	}
	return nil
}

// Standard problem builders — match the Type URIs emitted by the Java
// and .NET ports so cross-runtime clients dispatch on identical strings.

const (
	TypeBadRequest    = "https://fireflyframework.org/problems/bad-request"
	TypeUnauthorized  = "https://fireflyframework.org/problems/unauthorized"
	TypeForbidden     = "https://fireflyframework.org/problems/forbidden"
	TypeNotFound      = "https://fireflyframework.org/problems/not-found"
	TypeConflict      = "https://fireflyframework.org/problems/conflict"
	TypeUnprocessable = "https://fireflyframework.org/problems/unprocessable-entity"
	TypeRateLimited   = "https://fireflyframework.org/problems/rate-limited"
	TypeInternal      = "https://fireflyframework.org/problems/internal-error"
	TypeValidation    = "https://fireflyframework.org/problems/validation"
	TypeIdempotency   = "https://fireflyframework.org/problems/idempotency-conflict"
)

// ProblemBadRequest returns a 400 Bad Request RFC 7807 envelope.
func ProblemBadRequest(detail string) *ProblemDetail {
	return NewProblem(TypeBadRequest, "Bad Request", http.StatusBadRequest, detail)
}

// ProblemUnauthorized returns a 401 Unauthorized RFC 7807 envelope.
func ProblemUnauthorized(detail string) *ProblemDetail {
	return NewProblem(TypeUnauthorized, "Unauthorized", http.StatusUnauthorized, detail)
}

// ProblemForbidden returns a 403 Forbidden RFC 7807 envelope.
func ProblemForbidden(detail string) *ProblemDetail {
	return NewProblem(TypeForbidden, "Forbidden", http.StatusForbidden, detail)
}

// ProblemNotFound returns a 404 Not Found RFC 7807 envelope.
func ProblemNotFound(detail string) *ProblemDetail {
	return NewProblem(TypeNotFound, "Not Found", http.StatusNotFound, detail)
}

// ProblemConflict returns a 409 Conflict RFC 7807 envelope.
func ProblemConflict(detail string) *ProblemDetail {
	return NewProblem(TypeConflict, "Conflict", http.StatusConflict, detail)
}

// ProblemUnprocessable returns a 422 Unprocessable Entity RFC 7807 envelope.
func ProblemUnprocessable(detail string) *ProblemDetail {
	return NewProblem(TypeUnprocessable, "Unprocessable Entity", http.StatusUnprocessableEntity, detail)
}

// ProblemRateLimited returns a 429 Too Many Requests RFC 7807 envelope.
func ProblemRateLimited(detail string) *ProblemDetail {
	return NewProblem(TypeRateLimited, "Too Many Requests", http.StatusTooManyRequests, detail)
}

// ProblemInternal returns a 500 Internal Server Error RFC 7807 envelope.
func ProblemInternal(detail string) *ProblemDetail {
	return NewProblem(TypeInternal, "Internal Server Error", http.StatusInternalServerError, detail)
}

// ProblemValidation returns a 422 Validation Failed RFC 7807 envelope
// with [TypeValidation] as the type URI — used when a domain object
// passes structural decoding but fails semantic validation.
func ProblemValidation(detail string) *ProblemDetail {
	return NewProblem(TypeValidation, "Validation Failed", http.StatusUnprocessableEntity, detail)
}
