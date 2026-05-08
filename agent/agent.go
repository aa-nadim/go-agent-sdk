// Package agent runs a minimal tool loop: model → tool_calls → registry → model … until text or max steps.
package agent

import (
	"context"
	"fmt"

	"github.com/aa-nadim/go-agent-sdk/history"
	"github.com/aa-nadim/go-agent-sdk/message"
	"github.com/aa-nadim/go-agent-sdk/model"
	"github.com/aa-nadim/go-agent-sdk/tools"
)

// Config controls agent.Run behavior.
type Config struct {
	// MaxSteps bounds model+tool rounds (each round may invoke multiple tools). Default 16.
	MaxSteps int
}

// Run executes a tool-capable ChatModel against transcript hist until the model returns plain text
// (no tool_calls) or MaxSteps is exceeded. Seed hist with at least one user message before calling.
//
// If opts.Tools is empty and reg is non-nil, tools are taken from the registry.
// OpenAI populates ChatResult.ToolCalls; other providers may return empty tool calls until extended.
func Run(ctx context.Context, m model.ChatModel, reg *tools.Registry, hist *history.Buffer, opts model.Options, cfg Config) (string, error) {
	if hist == nil {
		return "", ErrNilHistory
	}
	maxSteps := cfg.MaxSteps
	if maxSteps <= 0 {
		maxSteps = 16
	}

	if reg != nil && len(opts.Tools) == 0 {
		opts.Tools = reg.ModelToolDefinitions()
	}

	for range maxSteps {
		res, err := m.Generate(ctx, hist.Messages(), opts)
		if err != nil {
			return "", err
		}

		if len(res.ToolCalls) == 0 {
			hist.Append(message.Message{
				Role:    message.RoleAssistant,
				Content: res.Text,
			})
			return res.Text, nil
		}

		if reg == nil {
			return "", ErrNilRegistry
		}

		hist.Append(message.Message{
			Role:      message.RoleAssistant,
			Content:   res.Text,
			ToolCalls: res.ToolCalls,
		})

		for _, tc := range res.ToolCalls {
			out, err := reg.Execute(ctx, tc.Name, tc.Arguments)
			if err != nil {
				return "", fmt.Errorf("agent: tool %q: %w", tc.Name, err)
			}
			hist.Append(message.Message{
				Role:       message.RoleTool,
				Content:    out,
				ToolCallID: tc.ID,
				Name:       tc.Name,
			})
		}
	}

	return "", ErrMaxSteps
}
