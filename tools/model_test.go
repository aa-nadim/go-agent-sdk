package tools

import (
	"context"
	"testing"
)

func TestRegistry_ModelToolDefinitions(t *testing.T) {
	r := NewRegistry()
	_ = r.Register(Definition{
		Name:        "a",
		Description: "b",
		Parameters:  []byte(`{"type":"object"}`),
	}, func(context.Context, string) (string, error) { return "", nil })

	defs := r.ModelToolDefinitions()
	if len(defs) != 1 || defs[0].Name != "a" || string(defs[0].Parameters) != `{"type":"object"}` {
		t.Fatalf("%+v", defs)
	}
}
