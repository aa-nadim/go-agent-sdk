// Package prompt renders prompt templates using Go's text/template.
package prompt

import (
	"bytes"
	"fmt"
	"text/template"
)

// Render parses templateText as a text/template and executes it with data (e.g. map[string]any).
func Render(templateText string, data any) (string, error) {
	t, err := template.New("prompt").Parse(templateText)
	if err != nil {
		return "", fmt.Errorf("prompt: parse template: %w", err)
	}
	var buf bytes.Buffer
	if err := t.Execute(&buf, data); err != nil {
		return "", fmt.Errorf("prompt: execute template: %w", err)
	}
	return buf.String(), nil
}
