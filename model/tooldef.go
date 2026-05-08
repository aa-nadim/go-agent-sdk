package model

import "encoding/json"

// ToolDefinition describes a callable tool for providers that support tool use (e.g. OpenAI).
type ToolDefinition struct {
	Name        string
	Description string
	Parameters  json.RawMessage // JSON Schema object
}
