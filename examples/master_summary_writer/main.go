// Example: Master → Summary → Writer pipeline (three sequential agents, one ChatModel).
//
// Environment: same as examples/multi — PROVIDER, OPENAI_API_KEY / ANTHROPIC_API_KEY, models OPENAI_MODEL / ANTHROPIC_MODEL / OLLAMA_MODEL.
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/aa-nadim/go-agent-sdk/model"
	"github.com/aa-nadim/go-agent-sdk/providers/factory"
	"github.com/aa-nadim/go-agent-sdk/team"
)

func main() {
	m, kind, err := factory.NewFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	opts := model.Options{
		Temperature: 0.3,
		MaxTokens:   1024,
	}
	switch kind {
	case factory.OpenAI:
		opts.Model = getenv("OPENAI_MODEL", "gpt-4o-mini")
	case factory.Anthropic:
		opts.Model = getenv("ANTHROPIC_MODEL", "claude-3-5-sonnet-20241022")
	case factory.Ollama:
		opts.Model = getenv("OLLAMA_MODEL", "gemma4:e2b")
	default:
		log.Fatalf("unsupported provider %q", kind)
	}

	pipe := team.NewDefaultPipeline(m, opts)
	ctx := context.Background()

	userGoal := getenv("USER_GOAL", "Explain how our SDK chains three agents for documentation readers.")
	longCtx := getenv("LONG_CONTEXT", "")
	constraints := getenv("WRITER_CONSTRAINTS", "Output: short markdown with ## headings; max 250 words.")

	out, err := pipe.Run(ctx, team.Input{
		UserGoal:          userGoal,
		LongContext:       longCtx,
		WriterConstraints: constraints,
	})
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("--- Master plan ---")
	fmt.Println(out.Plan)
	fmt.Println("\n--- Summary ---")
	fmt.Println(out.Summary)
	fmt.Println("\n--- Writer output ---")
	fmt.Println(out.Final)
}

func getenv(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
