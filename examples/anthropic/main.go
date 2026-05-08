// Example: call Anthropic Messages API via model.ChatModel.
//
// Environment:
//
//	ANTHROPIC_API_KEY — required
//	ANTHROPIC_MODEL   — optional, default claude-3-5-sonnet-20241022
//	ANTHROPIC_BASE_URL — optional, default https://api.anthropic.com
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/aa-nadim/go-agent-sdk/message"
	"github.com/aa-nadim/go-agent-sdk/model"
	"github.com/aa-nadim/go-agent-sdk/providers/anthropic"
)

func main() {
	apiKey := os.Getenv("ANTHROPIC_API_KEY")
	if apiKey == "" {
		log.Fatal("ANTHROPIC_API_KEY is required")
	}
	mdl := os.Getenv("ANTHROPIC_MODEL")
	if mdl == "" {
		mdl = "claude-3-5-sonnet-20241022"
	}

	opts := []anthropic.Option{}
	if b := os.Getenv("ANTHROPIC_BASE_URL"); b != "" {
		opts = append(opts, anthropic.WithBaseURL(b))
	}
	c := anthropic.New(apiKey, opts...)

	out, err := c.Generate(context.Background(), []message.Message{
		{Role: message.RoleSystem, Content: "Be concise."},
		{Role: message.RoleUser, Content: "Name two Go keywords."},
	}, model.Options{
		Model:       mdl,
		MaxTokens:   128,
		Temperature: 0.3,
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(out.Text)
	if out.Usage.TotalTokens > 0 {
		fmt.Fprintf(os.Stderr, "tokens: %+v\n", out.Usage)
	}
}
