package tools

import (
	"encoding/json"

	"github.com/aa-nadim/go-agent-sdk/model"
)

// ModelToolDefinitions converts registered definitions into model.ToolDefinition values for Options.Tools.
func (r *Registry) ModelToolDefinitions() []model.ToolDefinition {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]model.ToolDefinition, 0, len(r.defs))
	for _, d := range r.defs {
		var params json.RawMessage
		if len(d.Parameters) > 0 {
			params = json.RawMessage(d.Parameters)
		}
		out = append(out, model.ToolDefinition{
			Name:        d.Name,
			Description: d.Description,
			Parameters:  params,
		})
	}
	return out
}
