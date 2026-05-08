package openai

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/aa-nadim/go-agent-sdk/errs"
	"github.com/aa-nadim/go-agent-sdk/message"
	"github.com/aa-nadim/go-agent-sdk/model"
)

func TestClient_Generate(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/chat/completions" {
			http.NotFound(w, r)
			return
		}
		if r.Header.Get("Authorization") != "Bearer sk-test" {
			http.Error(w, "auth", http.StatusUnauthorized)
			return
		}
		body, _ := io.ReadAll(r.Body)
		var req struct {
			Model    string `json:"model"`
			Messages []struct {
				Role    string `json:"role"`
				Content string `json:"content"`
			} `json:"messages"`
		}
		if err := json.Unmarshal(body, &req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if req.Model != "gpt-4o-mini" || len(req.Messages) != 1 {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"choices":[{"message":{"role":"assistant","content":"hello"}}],
			"usage":{"prompt_tokens":1,"completion_tokens":2,"total_tokens":3}
		}`))
	}))
	defer ts.Close()

	c := New("sk-test", WithBaseURL(ts.URL), WithHTTPClient(ts.Client()))
	res, err := c.Generate(context.Background(), []message.Message{
		{Role: message.RoleUser, Content: "hi"},
	}, model.Options{Model: "gpt-4o-mini"})
	if err != nil {
		t.Fatal(err)
	}
	if res.Text != "hello" {
		t.Fatalf("text = %q", res.Text)
	}
	if res.Usage.TotalTokens != 3 {
		t.Fatalf("usage = %+v", res.Usage)
	}
}

func TestClient_Generate_HTTPError(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"error":{"message":"bad"}}`))
	}))
	defer ts.Close()

	c := New("sk", WithBaseURL(ts.URL), WithHTTPClient(ts.Client()))
	_, err := c.Generate(context.Background(), []message.Message{
		{Role: message.RoleUser, Content: "hi"},
	}, model.Options{Model: "m"})
	if err == nil || !strings.Contains(err.Error(), "bad") {
		t.Fatalf("expected api error, got %v", err)
	}
	var he *errs.HTTPError
	if !errors.As(err, &he) || he.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected HTTPError 400, got %v", err)
	}
}

func TestClient_Generate_Validation(t *testing.T) {
	c := New("k")
	_, err := c.Generate(context.Background(), nil, model.Options{Model: "m"})
	if err != model.ErrNoMessages {
		t.Fatalf("got %v", err)
	}
}
