// Example: prompt template + chat model using chain.SimpleChain.
//
// Environment:
//
//	OPENAI_API_KEY — required
//	OPENAI_MODEL   — optional, default gpt-4o-mini
package main

import (
	"context"
	"log"
	"os"
	"strings"

	"github.com/aa-nadim/go-agent-sdk/chain"
	"github.com/aa-nadim/go-agent-sdk/model"
	"github.com/aa-nadim/go-agent-sdk/providers/openai"
)

func main() {
	apiKey := os.Getenv("OPENAI_API_KEY")
	if apiKey == "" {
		log.Fatal("OPENAI_API_KEY is required")
	}
	mdl := os.Getenv("OPENAI_MODEL")
	if mdl == "" {
		mdl = "gpt-4o-mini"
	}

	c := openai.New(apiKey)
	sc := &chain.SimpleChain{
		Template:      "Translate to {{.lang}}: {{.text}}",
		SystemMessage: "Answer with only the translation, no quotes.",
		Model:         c,
		Options: model.Options{
			Model:       mdl,
			Temperature: 0.1,
			MaxTokens:   128,
		},
		Parse: func(s string) (string, error) { return strings.TrimSpace(s), nil },
	}

	out, err := sc.Run(context.Background(), map[string]any{
		"lang": "French",
		"text": "Good morning",
	})
	if err != nil {
		log.Fatal(err)
	}
	println(out)
}
