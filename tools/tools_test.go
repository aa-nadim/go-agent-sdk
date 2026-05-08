package tools

import (
	"context"
	"testing"
)

func TestRegistry(t *testing.T) {
	r := NewRegistry()
	err := r.Register(Definition{Name: "add", Description: "sum", Parameters: []byte(`{}`)}, func(ctx context.Context, argumentsJSON string) (string, error) {
		return "42", nil
	})
	if err != nil {
		t.Fatal(err)
	}
	out, err := r.Execute(context.Background(), "add", `{}`)
	if err != nil || out != "42" {
		t.Fatalf("%v %s", err, out)
	}
	_, err = r.Execute(context.Background(), "missing", `{}`)
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestRegister_validation(t *testing.T) {
	r := NewRegistry()
	if err := r.Register(Definition{Name: ""}, func(context.Context, string) (string, error) { return "", nil }); err == nil {
		t.Fatal("expected error")
	}
	if err := r.Register(Definition{Name: "x"}, nil); err == nil {
		t.Fatal("expected error")
	}
}
