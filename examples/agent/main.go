// Example: OpenAI tool loop via agent.Run (requires OPENAI_API_KEY).
package main

import (
	"context"
	"log"
	"os"

	"github.com/aa-nadim/go-agent-sdk/agent"
	"github.com/aa-nadim/go-agent-sdk/history"
	"github.com/aa-nadim/go-agent-sdk/message"
	"github.com/aa-nadim/go-agent-sdk/model"
	"github.com/aa-nadim/go-agent-sdk/providers/openai"
	"github.com/aa-nadim/go-agent-sdk/tools"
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

	reg := tools.NewRegistry()
	reg.MustRegister(tools.Definition{
		Name:        "current_time_utc",
		Description: "Returns the current time as an RFC3339 string in UTC (stub).",
		Parameters:  []byte(`{"type":"object","properties":{}}`),
	}, func(ctx context.Context, argumentsJSON string) (string, error) {
		return `{"utc":"2026-05-08T12:00:00Z"}`, nil
	})

	h := history.NewBuffer()
	h.Append(message.Message{
		Role:    message.RoleUser,
		Content: "What time is it? Call current_time_utc and reply with one short sentence including the utc field.",
	})

	c := openai.New(apiKey)
	out, err := agent.Run(context.Background(), c, reg, h, model.Options{
		Model:       mdl,
		Temperature: 0.2,
		MaxTokens:   256,
	}, agent.Config{MaxSteps: 8})
	if err != nil {
		log.Fatal(err)
	}
	println(out)
}
