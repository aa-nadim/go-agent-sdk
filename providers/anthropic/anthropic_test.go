package anthropic

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/aa-nadim/go-agent-sdk/message"
	"github.com/aa-nadim/go-agent-sdk/model"
)

func TestClient_Generate(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/messages" {
			http.NotFound(w, r)
			return
		}
		if r.Header.Get("x-api-key") != "k-test" {
			http.Error(w, "auth", http.StatusUnauthorized)
			return
		}
		body, _ := io.ReadAll(r.Body)
		var req messagesRequest
		if err := json.Unmarshal(body, &req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if req.Model != "claude-3-5-sonnet-20241022" || len(req.Messages) != 1 {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		resp := messagesResponse{
			Content: []struct {
				Type string `json:"type"`
				Text string `json:"text"`
			}{
				{Type: "text", Text: "hi there"},
			},
			Usage: struct {
				InputTokens  int `json:"input_tokens"`
				OutputTokens int `json:"output_tokens"`
			}{InputTokens: 5, OutputTokens: 7},
		}
		_ = json.NewEncoder(w).Encode(resp)
	}))
	defer ts.Close()

	c := New("k-test", WithBaseURL(ts.URL), WithHTTPClient(ts.Client()))
	res, err := c.Generate(context.Background(), []message.Message{
		{Role: message.RoleUser, Content: "hello"},
	}, model.Options{Model: "claude-3-5-sonnet-20241022", MaxTokens: 256})
	if err != nil {
		t.Fatal(err)
	}
	if res.Text != "hi there" {
		t.Fatalf("text = %q", res.Text)
	}
	if res.Usage.PromptTokens != 5 || res.Usage.CompletionTokens != 7 {
		t.Fatalf("usage = %+v", res.Usage)
	}
}

func TestClient_Generate_SystemBundled(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		var req messagesRequest
		if err := json.Unmarshal(body, &req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if req.System != "be brief" {
			http.Error(w, "system", http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(messagesResponse{
			Content: []struct {
				Type string `json:"type"`
				Text string `json:"text"`
			}{{Type: "text", Text: "ok"}},
			Usage: struct {
				InputTokens  int `json:"input_tokens"`
				OutputTokens int `json:"output_tokens"`
			}{},
		})
	}))
	defer ts.Close()

	c := New("k", WithBaseURL(ts.URL), WithHTTPClient(ts.Client()))
	_, err := c.Generate(context.Background(), []message.Message{
		{Role: message.RoleSystem, Content: "be brief"},
		{Role: message.RoleUser, Content: "ping"},
	}, model.Options{Model: "claude-3-5-sonnet-20241022"})
	if err != nil {
		t.Fatal(err)
	}
}

func TestClient_Generate_ErrorBody(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"error":{"type":"invalid_request_error","message":"nope"}}`))
	}))
	defer ts.Close()

	c := New("k", WithBaseURL(ts.URL), WithHTTPClient(ts.Client()))
	_, err := c.Generate(context.Background(), []message.Message{
		{Role: message.RoleUser, Content: "x"},
	}, model.Options{Model: "m"})
	if err == nil || !strings.Contains(err.Error(), "nope") {
		t.Fatalf("got %v", err)
	}
}
