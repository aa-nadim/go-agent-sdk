package openai

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/aa-nadim/go-agent-sdk/message"
	"github.com/aa-nadim/go-agent-sdk/model"
)

func TestClient_Generate_WithTools(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		var req struct {
			Tools      []json.RawMessage `json:"tools,omitempty"`
			ToolChoice interface{}       `json:"tool_choice,omitempty"`
		}
		if err := json.Unmarshal(body, &req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		tc, _ := req.ToolChoice.(string)
		if len(req.Tools) != 1 || tc != "auto" {
			http.Error(w, "missing tools", http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"choices":[{"message":{
				"role":"assistant",
				"content":null,
				"tool_calls":[{
					"id":"call_x",
					"type":"function",
					"function":{"name":"fn","arguments":"{}"}
				}]
			}}],
			"usage":{"prompt_tokens":0,"completion_tokens":0,"total_tokens":0}
		}`))
	}))
	defer ts.Close()

	c := New("sk", WithBaseURL(ts.URL), WithHTTPClient(ts.Client()))
	res, err := c.Generate(context.Background(), []message.Message{
		{Role: message.RoleUser, Content: "hi"},
	}, model.Options{
		Model: "gpt-4o-mini",
		Tools: []model.ToolDefinition{
			{Name: "fn", Description: "d", Parameters: json.RawMessage(`{"type":"object"}`)},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.ToolCalls) != 1 || res.ToolCalls[0].Name != "fn" {
		t.Fatalf("%+v", res.ToolCalls)
	}
}
