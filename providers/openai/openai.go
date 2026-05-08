// Package openai implements model.ChatModel using github.com/sashabaranov/go-openai (Chat Completions).
package openai

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	oa "github.com/sashabaranov/go-openai"

	"github.com/aa-nadim/go-agent-sdk/errs"
	"github.com/aa-nadim/go-agent-sdk/message"
	"github.com/aa-nadim/go-agent-sdk/model"
)

// Client wraps the sashabaranov/go-openai client.
type Client struct {
	sdk *oa.Client
}

// Option configures Client construction (applied to the upstream SDK config).
type Option func(*oa.ClientConfig)

// WithBaseURL sets the API base URL (default https://api.openai.com/v1).
func WithBaseURL(url string) Option {
	return func(cfg *oa.ClientConfig) {
		if url != "" {
			cfg.BaseURL = strings.TrimRight(url, "/")
		}
	}
}

// WithHTTPClient sets the HTTP client used for requests.
func WithHTTPClient(h *http.Client) Option {
	return func(cfg *oa.ClientConfig) {
		if h != nil {
			cfg.HTTPClient = h
		}
	}
}

// New returns a Client that sends Authorization: Bearer <apiKey>.
func New(apiKey string, opts ...Option) *Client {
	cfg := oa.DefaultConfig(apiKey)
	for _, o := range opts {
		o(&cfg)
	}
	return &Client{sdk: oa.NewClientWithConfig(cfg)}
}

// Generate implements model.ChatModel.
func (c *Client) Generate(ctx context.Context, msgs []message.Message, opts model.Options) (model.ChatResult, error) {
	if opts.Model == "" {
		return model.ChatResult{}, model.ErrEmptyModel
	}
	if len(msgs) == 0 {
		return model.ChatResult{}, model.ErrNoMessages
	}
	if err := model.ValidateMessages(msgs); err != nil {
		return model.ChatResult{}, err
	}

	sdkMsgs, err := toSDKMessages(msgs)
	if err != nil {
		return model.ChatResult{}, err
	}

	req := oa.ChatCompletionRequest{
		Model:    opts.Model,
		Messages: sdkMsgs,
		Stream:   false,
	}
	if opts.Temperature != 0 {
		req.Temperature = float32(opts.Temperature)
	}
	if opts.MaxTokens > 0 {
		req.MaxTokens = opts.MaxTokens
	}
	if len(opts.Stop) > 0 {
		req.Stop = opts.Stop
	}
	if len(opts.Tools) > 0 {
		req.Tools = toSDKTools(opts.Tools)
		tc := opts.ToolChoice
		if tc == "" {
			tc = "auto"
		}
		req.ToolChoice = tc
	}

	resp, err := c.sdk.CreateChatCompletion(ctx, req)
	if err != nil {
		return model.ChatResult{}, mapSDKError(err)
	}
	if len(resp.Choices) == 0 {
		return model.ChatResult{}, fmt.Errorf("openai: empty choices")
	}

	rm := resp.Choices[0].Message
	var tcalls []message.ToolCall
	for _, tc := range rm.ToolCalls {
		tcalls = append(tcalls, message.ToolCall{
			ID:        tc.ID,
			Name:      tc.Function.Name,
			Arguments: tc.Function.Arguments,
		})
	}

	return model.ChatResult{
		Text:      rm.Content,
		ToolCalls: tcalls,
		Usage: model.Usage{
			PromptTokens:     resp.Usage.PromptTokens,
			CompletionTokens: resp.Usage.CompletionTokens,
			TotalTokens:      resp.Usage.TotalTokens,
		},
	}, nil
}

func mapSDKError(err error) error {
	var apiErr *oa.APIError
	if errors.As(err, &apiErr) && apiErr.HTTPStatusCode != 0 {
		return fmt.Errorf("openai: %w", errs.NewHTTPError("openai", apiErr.HTTPStatusCode, "", apiErr.Message))
	}
	var reqErr *oa.RequestError
	if errors.As(err, &reqErr) {
		body := ""
		if len(reqErr.Body) > 0 {
			body = string(reqErr.Body)
		}
		apiMsg := ""
		if reqErr.Err != nil {
			apiMsg = reqErr.Err.Error()
		}
		return fmt.Errorf("openai: %w", errs.NewHTTPError("openai", reqErr.HTTPStatusCode, body, apiMsg))
	}
	return fmt.Errorf("openai: %w", err)
}

func toSDKMessages(msgs []message.Message) ([]oa.ChatCompletionMessage, error) {
	out := make([]oa.ChatCompletionMessage, 0, len(msgs))
	for _, m := range msgs {
		switch m.Role {
		case message.RoleTool:
			if m.ToolCallID == "" {
				return nil, fmt.Errorf("openai: tool message missing tool_call_id")
			}
			out = append(out, oa.ChatCompletionMessage{
				Role:       oa.ChatMessageRoleTool,
				Content:    m.Content,
				ToolCallID: m.ToolCallID,
			})
		case message.RoleAssistant:
			cm := oa.ChatCompletionMessage{
				Role:    oa.ChatMessageRoleAssistant,
				Content: m.Content,
			}
			for _, tc := range m.ToolCalls {
				cm.ToolCalls = append(cm.ToolCalls, oa.ToolCall{
					ID:   tc.ID,
					Type: oa.ToolTypeFunction,
					Function: oa.FunctionCall{
						Name:      tc.Name,
						Arguments: tc.Arguments,
					},
				})
			}
			out = append(out, cm)
		default:
			out = append(out, oa.ChatCompletionMessage{
				Role:    string(m.Role),
				Content: m.Content,
			})
		}
	}
	return out, nil
}

func toSDKTools(defs []model.ToolDefinition) []oa.Tool {
	out := make([]oa.Tool, 0, len(defs))
	for _, d := range defs {
		params := any(json.RawMessage(`{"type":"object","properties":{}}`))
		if len(d.Parameters) > 0 {
			params = json.RawMessage(d.Parameters)
		}
		out = append(out, oa.Tool{
			Type: oa.ToolTypeFunction,
			Function: &oa.FunctionDefinition{
				Name:        d.Name,
				Description: d.Description,
				Parameters:  params,
			},
		})
	}
	return out
}
