package ollama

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
		if r.URL.Path != "/api/chat" {
			http.NotFound(w, r)
			return
		}
		body, _ := io.ReadAll(r.Body)
		var req chatRequest
		if err := json.Unmarshal(body, &req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if req.Model != "gemma4:e2b" || len(req.Messages) != 1 || req.Stream {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(chatResponse{
			Model:   "gemma4:e2b",
			Message: ollamaMessage{Role: "assistant", Content: "hey"},
			Done:    true,
		})
	}))
	defer ts.Close()

	c := New(WithBaseURL(ts.URL), WithHTTPClient(ts.Client()))
	res, err := c.Generate(context.Background(), []message.Message{
		{Role: message.RoleUser, Content: "yo"},
	}, model.Options{Model: "gemma4:e2b", Temperature: 0.2})
	if err != nil {
		t.Fatal(err)
	}
	if res.Text != "hey" {
		t.Fatalf("text = %q", res.Text)
	}
}

func TestClient_Generate_HTTPError(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "missing model", http.StatusNotFound)
	}))
	defer ts.Close()

	c := New(WithBaseURL(ts.URL), WithHTTPClient(ts.Client()))
	_, err := c.Generate(context.Background(), []message.Message{
		{Role: message.RoleUser, Content: "x"},
	}, model.Options{Model: "m"})
	if err == nil || !strings.Contains(err.Error(), "404") {
		t.Fatalf("got %v", err)
	}
}
