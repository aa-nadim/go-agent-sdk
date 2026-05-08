package team

import (
	"context"
	"strings"
	"testing"

	"github.com/aa-nadim/go-agent-sdk/message"
	"github.com/aa-nadim/go-agent-sdk/model"
)

type seqStub struct {
	n int
}

func (s *seqStub) Generate(ctx context.Context, messages []message.Message, opts model.Options) (model.ChatResult, error) {
	s.n++
	switch s.n {
	case 1:
		return model.ChatResult{Text: "plan-A"}, nil
	case 2:
		return model.ChatResult{Text: "summary-B"}, nil
	default:
		return model.ChatResult{Text: "final-C"}, nil
	}
}

func TestPipeline_Run(t *testing.T) {
	p := &Pipeline{
		Model:       &seqStub{},
		BaseOptions: model.Options{Model: "x"},
	}
	mm, sm, wr := DefaultAgents()
	p.Master, p.Summary, p.Writer = mm, sm, wr

	out, err := p.Run(context.Background(), Input{
		UserGoal:          "ship feature X",
		LongContext:       "long doc text",
		WriterConstraints: "two paragraphs",
	})
	if err != nil {
		t.Fatal(err)
	}
	if out.Plan != "plan-A" || out.Summary != "summary-B" || out.Final != "final-C" {
		t.Fatalf("%+v", out)
	}
}

func TestPipeline_Run_validation(t *testing.T) {
	p := NewDefaultPipeline(&seqStub{}, model.Options{})
	_, err := p.Run(context.Background(), Input{})
	if err == nil || !strings.Contains(err.Error(), "UserGoal") {
		t.Fatalf("got %v", err)
	}
}
