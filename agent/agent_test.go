package agent

import (
	"context"
	"testing"

	"github.com/aa-nadim/go-agent-sdk/history"
	"github.com/aa-nadim/go-agent-sdk/message"
	"github.com/aa-nadim/go-agent-sdk/model"
	"github.com/aa-nadim/go-agent-sdk/tools"
)

type seqModel struct {
	n int
}

func (s *seqModel) Generate(ctx context.Context, messages []message.Message, opts model.Options) (model.ChatResult, error) {
	s.n++
	if s.n == 1 {
		return model.ChatResult{
			ToolCalls: []message.ToolCall{
				{ID: "call_1", Name: "ping", Arguments: `{}`},
			},
		}, nil
	}
	return model.ChatResult{Text: "all done"}, nil
}

func TestRun_toolThenText(t *testing.T) {
	reg := tools.NewRegistry()
	_ = reg.Register(tools.Definition{
		Name:        "ping",
		Description: "test",
		Parameters:  []byte(`{"type":"object"}`),
	}, func(ctx context.Context, argumentsJSON string) (string, error) {
		return "pong", nil
	})

	h := history.NewBuffer()
	h.Append(message.Message{Role: message.RoleUser, Content: "go"})

	out, err := Run(context.Background(), &seqModel{}, reg, h, model.Options{Model: "stub"}, Config{MaxSteps: 5})
	if err != nil {
		t.Fatal(err)
	}
	if out != "all done" {
		t.Fatalf("out=%q", out)
	}
}

func TestRun_nilHistory(t *testing.T) {
	_, err := Run(context.Background(), &seqModel{}, tools.NewRegistry(), nil, model.Options{}, Config{})
	if err != ErrNilHistory {
		t.Fatalf("got %v", err)
	}
}
