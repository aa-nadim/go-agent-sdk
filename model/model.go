// Package model defines the ChatModel abstraction, generation options, and results.
package model

import (
	"context"

	"github.com/aa-nadim/go-agent-sdk/message"
)

// Options configures a single generate call. Not every provider honors every field;
// see README compatibility matrix.
type Options struct {
	Model       string
	Temperature float64
	MaxTokens   int
	Stop        []string
	// Stream requests token streaming. MVP Generate ignores this; reserved for a future Stream API.
	Stream bool
	// Tools registers functions for models that support tool calling (OpenAI). Ignored elsewhere until implemented.
	Tools []ToolDefinition
	// ToolChoice is provider-specific; OpenAI: "", "auto", "none", "required", or a function lock JSON object.
	ToolChoice string
}

// Usage reports token counts when the provider returns them.
type Usage struct {
	PromptTokens     int
	CompletionTokens int
	TotalTokens      int
}

// ChatResult is the outcome of a non-streaming generate call.
type ChatResult struct {
	Text  string
	Usage Usage
	// ToolCalls is set when the assistant requests tool invocations (OpenAI tool_calls).
	ToolCalls []message.ToolCall
}

// ChatModel is implemented by provider clients that call remote chat APIs.
type ChatModel interface {
	Generate(ctx context.Context, messages []message.Message, opts Options) (ChatResult, error)
}
