// Example: call OpenAI Chat Completions via model.ChatModel.
//
// Environment:
//
//	OPENAI_API_KEY — required (unless using a gateway that omits auth)
//	OPENAI_MODEL    — optional, default gpt-4o-mini
//	OPENAI_BASE_URL — optional, default https://api.openai.com/v1
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/aa-nadim/go-agent-sdk/message"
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

	opts := []openai.Option{}
	if b := os.Getenv("OPENAI_BASE_URL"); b != "" {
		opts = append(opts, openai.WithBaseURL(b))
	}
	c := openai.New(apiKey, opts...)

	out, err := c.Generate(context.Background(), []message.Message{
		{Role: message.RoleSystem, Content: "Reply in one short sentence."},
		{Role: message.RoleUser, Content: "What is Go used for?"},
	}, model.Options{
		Model:       mdl,
		Temperature: 0.2,
		MaxTokens:   128,
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(out.Text)
	if out.Usage.TotalTokens > 0 {
		fmt.Fprintf(os.Stderr, "tokens: %+v\n", out.Usage)
	}
}
