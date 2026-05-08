// Package tools registers callable tools (name, JSON Schema, handler) for agent-style flows.
package tools

import (
	"context"
	"fmt"
	"sync"
)

// Definition describes a tool exposed to a model (wire-neutral; map to provider format in adapters).
type Definition struct {
	Name        string
	Description string
	// Parameters is a JSON Schema object describing arguments (e.g. {"type":"object",...}).
	Parameters []byte
}

// Handler runs when a tool is invoked; argumentsJSON is the raw JSON arguments object from the model.
type Handler func(ctx context.Context, argumentsJSON string) (string, error)

// Registry maps tool names to definitions and handlers.
type Registry struct {
	mu       sync.RWMutex
	defs     map[string]Definition
	handlers map[string]Handler
}

// NewRegistry returns an empty Registry.
func NewRegistry() *Registry {
	return &Registry{
		defs:     make(map[string]Definition),
		handlers: make(map[string]Handler),
	}
}

// Register adds or replaces a tool. Name must match Definition.Name.
func (r *Registry) Register(d Definition, h Handler) error {
	if d.Name == "" {
		return fmt.Errorf("tools: empty tool name")
	}
	if h == nil {
		return fmt.Errorf("tools: nil handler for %q", d.Name)
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.defs[d.Name] = d
	r.handlers[d.Name] = h
	return nil
}

// MustRegister calls Register and panics on error.
func (r *Registry) MustRegister(d Definition, h Handler) {
	if err := r.Register(d, h); err != nil {
		panic(err)
	}
}

// Definitions returns a snapshot slice (order undefined).
func (r *Registry) Definitions() []Definition {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]Definition, 0, len(r.defs))
	for _, d := range r.defs {
		out = append(out, d)
	}
	return out
}

// Names returns registered tool names (order undefined).
func (r *Registry) Names() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]string, 0, len(r.defs))
	for n := range r.defs {
		out = append(out, n)
	}
	return out
}

// Execute runs the handler for name with JSON arguments.
func (r *Registry) Execute(ctx context.Context, name, argumentsJSON string) (string, error) {
	r.mu.RLock()
	h, ok := r.handlers[name]
	r.mu.RUnlock()
	if !ok {
		return "", fmt.Errorf("tools: unknown tool %q", name)
	}
	return h(ctx, argumentsJSON)
}
