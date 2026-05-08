package factory

import (
	"testing"
)

func TestNew_validation(t *testing.T) {
	if _, err := New(OpenAI, Config{}); err == nil {
		t.Fatal("expected error")
	}
	if _, err := New(Anthropic, Config{}); err == nil {
		t.Fatal("expected error")
	}
	if _, err := New(Ollama, Config{}); err != nil {
		t.Fatal(err)
	}
	if _, err := New(Kind("nope"), Config{OpenAIAPIKey: "x"}); err == nil {
		t.Fatal("expected error")
	}
}

func TestAvailable_partial(t *testing.T) {
	cfg := Config{OpenAIAPIKey: "sk"}
	m := Available(cfg)
	if len(m) < 2 {
		t.Fatalf("got %d entries", len(m))
	}
	if _, ok := m[OpenAI]; !ok {
		t.Fatal("missing openai")
	}
	if _, ok := m[Ollama]; !ok {
		t.Fatal("missing ollama")
	}
}
