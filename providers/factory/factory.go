// Package factory builds model.ChatModel instances for OpenAI, Anthropic, and Ollama from config or env.
package factory

import (
	"fmt"
	"os"
	"strings"

	"github.com/aa-nadim/go-agent-sdk/model"
	"github.com/aa-nadim/go-agent-sdk/providers/anthropic"
	"github.com/aa-nadim/go-agent-sdk/providers/ollama"
	"github.com/aa-nadim/go-agent-sdk/providers/openai"
)

// Kind selects which backend to construct.
type Kind string

const (
	OpenAI    Kind = "openai"
	Anthropic Kind = "anthropic"
	Ollama    Kind = "ollama"
)

// Config holds optional API keys and base URLs for each provider.
type Config struct {
	OpenAIAPIKey     string
	OpenAIBaseURL    string
	AnthropicAPIKey  string
	AnthropicBaseURL string
	OllamaBaseURL    string
}

// New returns a ChatModel for the given kind. Required credentials must be set or New returns an error.
func New(kind Kind, cfg Config) (model.ChatModel, error) {
	switch strings.ToLower(string(kind)) {
	case string(OpenAI):
		if cfg.OpenAIAPIKey == "" {
			return nil, fmt.Errorf("factory: OpenAIAPIKey is required")
		}
		var opts []openai.Option
		if cfg.OpenAIBaseURL != "" {
			opts = append(opts, openai.WithBaseURL(cfg.OpenAIBaseURL))
		}
		return openai.New(cfg.OpenAIAPIKey, opts...), nil
	case string(Anthropic):
		if cfg.AnthropicAPIKey == "" {
			return nil, fmt.Errorf("factory: AnthropicAPIKey is required")
		}
		var opts []anthropic.Option
		if cfg.AnthropicBaseURL != "" {
			opts = append(opts, anthropic.WithBaseURL(cfg.AnthropicBaseURL))
		}
		return anthropic.New(cfg.AnthropicAPIKey, opts...), nil
	case string(Ollama):
		var opts []ollama.Option
		if cfg.OllamaBaseURL != "" {
			opts = append(opts, ollama.WithBaseURL(cfg.OllamaBaseURL))
		}
		return ollama.New(opts...), nil
	default:
		return nil, fmt.Errorf("factory: unknown provider kind %q", kind)
	}
}

// Available returns every Kind that has minimum configuration and constructs a ChatModel for each.
// OpenAI and Anthropic require API keys; Ollama only requires local runtime (no key).
func Available(cfg Config) map[Kind]model.ChatModel {
	out := make(map[Kind]model.ChatModel)
	if cfg.OpenAIAPIKey != "" {
		m, _ := New(OpenAI, cfg)
		if m != nil {
			out[OpenAI] = m
		}
	}
	if cfg.AnthropicAPIKey != "" {
		m, _ := New(Anthropic, cfg)
		if m != nil {
			out[Anthropic] = m
		}
	}
	// Ollama is always “available” from a configuration standpoint (no key).
	m, _ := New(Ollama, cfg)
	if m != nil {
		out[Ollama] = m
	}
	return out
}

// ConfigFromEnv loads Config from standard environment variables.
//
//   - OPENAI_API_KEY, OPENAI_BASE_URL
//   - ANTHROPIC_API_KEY, ANTHROPIC_BASE_URL
//   - OLLAMA_BASE_URL or OLLAMA_HOST (either sets the Ollama base URL)
func ConfigFromEnv() Config {
	base := os.Getenv("OLLAMA_BASE_URL")
	if base == "" {
		base = os.Getenv("OLLAMA_HOST")
	}
	return Config{
		OpenAIAPIKey:     os.Getenv("OPENAI_API_KEY"),
		OpenAIBaseURL:    os.Getenv("OPENAI_BASE_URL"),
		AnthropicAPIKey:  os.Getenv("ANTHROPIC_API_KEY"),
		AnthropicBaseURL: os.Getenv("ANTHROPIC_BASE_URL"),
		OllamaBaseURL:    base,
	}
}

// KindFromEnv reads PROVIDER (openai | anthropic | ollama). Default is openai.
func KindFromEnv() Kind {
	k := strings.TrimSpace(strings.ToLower(os.Getenv("PROVIDER")))
	switch k {
	case "", string(OpenAI):
		return OpenAI
	case string(Anthropic):
		return Anthropic
	case string(Ollama):
		return Ollama
	default:
		return Kind(k)
	}
}

// NewFromEnv is shorthand for New(KindFromEnv(), ConfigFromEnv()).
func NewFromEnv() (model.ChatModel, Kind, error) {
	cfg := ConfigFromEnv()
	k := KindFromEnv()
	m, err := New(k, cfg)
	return m, k, err
}
