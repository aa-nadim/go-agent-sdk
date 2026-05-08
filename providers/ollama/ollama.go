// Package ollama implements model.ChatModel using the Ollama HTTP API (/api/chat).
package ollama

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

const defaultBaseURL = "http://127.0.0.1:11434"

// Client calls Ollama's local API.
type Client struct {
	baseURL    string
	httpClient *http.Client
}

// Option configures Client construction.
type Option func(*Client)

// WithBaseURL sets the Ollama base URL (default http://127.0.0.1:11434).
func WithBaseURL(url string) Option {
	return func(c *Client) {
		if url != "" {
			c.baseURL = strings.TrimRight(url, "/")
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

// New returns a Client. Ollama does not require an API key for local use.
func New(opts ...Option) *Client {
	c := &Client{
		baseURL:    defaultBaseURL,
		httpClient: http.DefaultClient,
	}
	for _, o := range opts {
		o(c)
	}
	return c
}

type chatRequest struct {
	Model    string            `json:"model"`
	Messages []ollamaMessage   `json:"messages"`
	Stream   bool              `json:"stream"`
	Options  *ollamaGenOptions `json:"options,omitempty"`
}

type ollamaMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type ollamaGenOptions struct {
	Temperature float64  `json:"temperature,omitempty"`
	Stop        []string `json:"stop,omitempty"`
	NumPredict  int      `json:"num_predict,omitempty"`
}

type chatResponse struct {
	Model   string        `json:"model"`
	Message ollamaMessage `json:"message"`
	Done    bool          `json:"done"`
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

	ollamaMsgs := make([]ollamaMessage, 0, len(msgs))
	for _, m := range msgs {
		if m.Role == message.RoleTool {
			return model.ChatResult{}, fmt.Errorf("ollama: tool messages are not supported in MVP")
		}
		ollamaMsgs = append(ollamaMsgs, ollamaMessage{
			Role:    string(m.Role),
			Content: m.Content,
		})
	}

	reqBody := chatRequest{
		Model:    opts.Model,
		Messages: ollamaMsgs,
		Stream:   false,
	}
	genOpts := &ollamaGenOptions{}
	if opts.Temperature != 0 {
		genOpts.Temperature = opts.Temperature
	}
	if opts.MaxTokens > 0 {
		genOpts.NumPredict = opts.MaxTokens
	}
	if len(opts.Stop) > 0 {
		genOpts.Stop = opts.Stop
	}
	if genOpts.Temperature != 0 || genOpts.NumPredict != 0 || len(genOpts.Stop) > 0 {
		reqBody.Options = genOpts
	}

	raw, err := json.Marshal(reqBody)
	if err != nil {
		return model.ChatResult{}, fmt.Errorf("ollama: encode request: %w", err)
	}

	url := c.baseURL + "/api/chat"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(raw))
	if err != nil {
		return model.ChatResult{}, fmt.Errorf("ollama: build request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return model.ChatResult{}, fmt.Errorf("ollama: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return model.ChatResult{}, fmt.Errorf("ollama: read body: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return model.ChatResult{}, fmt.Errorf("ollama: %w", errs.NewHTTPError("ollama", resp.StatusCode, string(body), ""))
	}

	var parsed chatResponse
	if err := json.Unmarshal(body, &parsed); err != nil {
		return model.ChatResult{}, fmt.Errorf("ollama: decode response: %w", err)
	}

	return model.ChatResult{
		Text:  parsed.Message.Content,
		Usage: model.Usage{},
	}, nil
}
