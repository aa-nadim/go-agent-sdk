// Example: same code path for OpenAI, Anthropic, or Ollama via providers/factory.
//
// Environment:
//
//	PROVIDER — openai (default) | anthropic | ollama
//	OPENAI_API_KEY — required when PROVIDER=openai
//	ANTHROPIC_API_KEY — required when PROVIDER=anthropic
//	Ollama: no key; optional OLLAMA_BASE_URL or OLLAMA_HOST (default http://127.0.0.1:11434 via client)
//
// Model env vars:
//
//	OPENAI_MODEL — optional
//	ANTHROPIC_MODEL — optional
//	OLLAMA_MODEL — optional
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/aa-nadim/go-agent-sdk/message"
	"github.com/aa-nadim/go-agent-sdk/model"
	"github.com/aa-nadim/go-agent-sdk/providers/factory"
)

func main() {
	m, kind, err := factory.NewFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	opts := model.Options{
		Temperature: 0.2,
		MaxTokens:   128,
	}

	switch kind {
	case factory.OpenAI:
		opts.Model = getenv("OPENAI_MODEL", "gpt-4o-mini")
	case factory.Anthropic:
		opts.Model = getenv("ANTHROPIC_MODEL", "claude-3-5-sonnet-20241022")
	case factory.Ollama:
		opts.Model = getenv("OLLAMA_MODEL", "gemma4:e2b")
	default:
		log.Fatalf("unknown provider %q", kind)
	}

	res, err := m.Generate(context.Background(), []message.Message{
		{Role: message.RoleUser, Content: "Say hello in exactly three words."},
	}, opts)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(res.Text)
}

func getenv(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
