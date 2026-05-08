// Package errs defines structured errors for HTTP transports so callers can use errors.As.
package errs

import (
	"fmt"
	"strings"
)

// HTTPError describes a non-success HTTP response from a provider.
type HTTPError struct {
	// Provider is a short label, e.g. "openai", "anthropic", "ollama".
	Provider string
	// StatusCode is the HTTP status (e.g. 401, 429).
	StatusCode int
	// Body is the raw response body (may be truncated in Error()).
	Body string
	// APIMessage is a provider-specific message parsed from JSON when available.
	APIMessage string
}

// Error implements error.
func (e *HTTPError) Error() string {
	if e == nil {
		return "<nil>"
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%s: HTTP %d", e.Provider, e.StatusCode)
	if e.APIMessage != "" {
		fmt.Fprintf(&b, ": %s", e.APIMessage)
	} else if e.Body != "" {
		fmt.Fprintf(&b, ": %s", truncateRunes(e.Body, 512))
	}
	return b.String()
}

// NewHTTPError returns an HTTPError. apiMessage may be empty.
func NewHTTPError(provider string, statusCode int, body, apiMessage string) *HTTPError {
	return &HTTPError{
		Provider:   provider,
		StatusCode: statusCode,
		Body:       body,
		APIMessage: apiMessage,
	}
}

func truncateRunes(s string, max int) string {
	if max <= 0 || len(s) <= max {
		return strings.TrimSpace(s)
	}
	return strings.TrimSpace(s[:max]) + "…"
}
