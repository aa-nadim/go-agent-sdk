// Example: call a local Ollama server (/api/chat).
//
// Prerequisites: install Ollama (https://ollama.com) and pull a model, e.g. `ollama pull gemma4:e2b`.
//
// Environment:
//
//	OLLAMA_HOST  — optional base URL, default http://127.0.0.1:11434
//	OLLAMA_MODEL — optional, default gemma4:e2b
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/aa-nadim/go-agent-sdk/message"
	"github.com/aa-nadim/go-agent-sdk/model"
	"github.com/aa-nadim/go-agent-sdk/providers/ollama"
)

func main() {
	mdl := os.Getenv("OLLAMA_MODEL")
	if mdl == "" {
		mdl = "gemma4:e2b"
	}

	opts := []ollama.Option{}
	if h := os.Getenv("OLLAMA_HOST"); h != "" {
		opts = append(opts, ollama.WithBaseURL(h))
	}
	c := ollama.New(opts...)

	out, err := c.Generate(context.Background(), []message.Message{
		{Role: message.RoleUser, Content: "Say hello in exactly three words."},
	}, model.Options{
		Model:       mdl,
		Temperature: 0.5,
		MaxTokens:   64,
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(out.Text)
}
