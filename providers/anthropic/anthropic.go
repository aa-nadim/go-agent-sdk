// Package anthropic implements model.ChatModel using the Anthropic Messages HTTP API.
package anthropic

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/aa-nadim/go-agent-sdk/errs"
	"github.com/aa-nadim/go-agent-sdk/message"
	"github.com/aa-nadim/go-agent-sdk/model"
)

const (
	defaultBaseURL    = "https://api.anthropic.com"
	defaultAPIVersion = "2023-06-01"
)

// Client calls Anthropic Messages API.
type Client struct {
	apiKey     string
	baseURL    string
	apiVersion string
	httpClient *http.Client
}

// Option configures Client construction.
type Option func(*Client)

// WithBaseURL sets the API base URL (default https://api.anthropic.com).
func WithBaseURL(url string) Option {
	return func(c *Client) {
		if url != "" {
			c.baseURL = strings.TrimRight(url, "/")
		}
	}
}

// WithAPIVersion sets the anthropic-version header (default 2023-06-01).
func WithAPIVersion(v string) Option {
	return func(c *Client) {
		if v != "" {
			c.apiVersion = v
		}
	}
}

// WithHTTPClient sets the HTTP client used for requests.
func WithHTTPClient(h *http.Client) Option {
	return func(c *Client) {
		if h != nil {
			c.httpClient = h
		}
	}
}

// New returns a Client using x-api-key authentication.
func New(apiKey string, opts ...Option) *Client {
	c := &Client{
		apiKey:     apiKey,
		baseURL:    defaultBaseURL,
		apiVersion: defaultAPIVersion,
		httpClient: http.DefaultClient,
	}
	for _, o := range opts {
		o(c)
	}
	return c
}

type textBlock struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

type apiMessage struct {
	Role    string      `json:"role"`
	Content []textBlock `json:"content"`
}

type messagesRequest struct {
	Model         string       `json:"model"`
	MaxTokens     int          `json:"max_tokens"`
	Messages      []apiMessage `json:"messages"`
	System        string       `json:"system,omitempty"`
	Temperature   *float64     `json:"temperature,omitempty"`
	StopSequences []string     `json:"stop_sequences,omitempty"`
	Stream        bool         `json:"stream,omitempty"`
}

type messagesResponse struct {
	Content []struct {
		Type string `json:"type"`
		Text string `json:"text"`
	} `json:"content"`
	Usage struct {
		InputTokens  int `json:"input_tokens"`
		OutputTokens int `json:"output_tokens"`
	} `json:"usage"`
	Error *struct {
		Type    string `json:"type"`
		Message string `json:"message"`
	} `json:"error"`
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

	system, conv, err := splitSystemAndConversation(msgs)
	if err != nil {
		return model.ChatResult{}, err
	}

	maxTok := opts.MaxTokens
	if maxTok <= 0 {
		maxTok = 4096
	}

	reqBody := messagesRequest{
		Model:     opts.Model,
		MaxTokens: maxTok,
		Messages:  conv,
		System:    system,
		Stream:    false,
	}
	if opts.Temperature != 0 {
		t := opts.Temperature
		reqBody.Temperature = &t
	}
	if len(opts.Stop) > 0 {
		reqBody.StopSequences = opts.Stop
	}

	raw, err := json.Marshal(reqBody)
	if err != nil {
		return model.ChatResult{}, fmt.Errorf("anthropic: encode request: %w", err)
	}

	url := c.baseURL + "/v1/messages"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(raw))
	if err != nil {
		return model.ChatResult{}, fmt.Errorf("anthropic: build request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-api-key", c.apiKey)
	req.Header.Set("anthropic-version", c.apiVersion)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return model.ChatResult{}, fmt.Errorf("anthropic: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return model.ChatResult{}, fmt.Errorf("anthropic: read body: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		var parsed messagesResponse
		_ = json.Unmarshal(body, &parsed)
		apiMsg := ""
		if parsed.Error != nil {
			apiMsg = parsed.Error.Message
		}
		return model.ChatResult{}, fmt.Errorf("anthropic: %w", errs.NewHTTPError("anthropic", resp.StatusCode, string(body), apiMsg))
	}

	var parsed messagesResponse
	if err := json.Unmarshal(body, &parsed); err != nil {
		return model.ChatResult{}, fmt.Errorf("anthropic: decode response: %w", err)
	}

	var text strings.Builder
	for _, block := range parsed.Content {
		if block.Type == "text" {
			text.WriteString(block.Text)
		}
	}

	return model.ChatResult{
		Text: text.String(),
		Usage: model.Usage{
			PromptTokens:     parsed.Usage.InputTokens,
			CompletionTokens: parsed.Usage.OutputTokens,
			TotalTokens:      parsed.Usage.InputTokens + parsed.Usage.OutputTokens,
		},
	}, nil
}

func splitSystemAndConversation(msgs []message.Message) (system string, conv []apiMessage, err error) {
	var sysParts []string
	for _, m := range msgs {
		switch m.Role {
		case message.RoleSystem:
			sysParts = append(sysParts, m.Content)
		case message.RoleTool:
			return "", nil, fmt.Errorf("anthropic: tool messages are not supported in MVP")
		case message.RoleUser, message.RoleAssistant:
			role := "user"
			if m.Role == message.RoleAssistant {
				role = "assistant"
			}
			conv = append(conv, apiMessage{
				Role: role,
				Content: []textBlock{
					{Type: "text", Text: m.Content},
				},
			})
		default:
			return "", nil, fmt.Errorf("anthropic: unsupported role %q", m.Role)
		}
	}
	if len(conv) == 0 {
		return "", nil, fmt.Errorf("anthropic: no user or assistant messages")
	}
	return strings.Join(sysParts, "\n\n"), conv, nil
}
