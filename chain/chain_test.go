package chain

import (
	"context"
	"strings"
	"testing"

	"github.com/aa-nadim/go-agent-sdk/message"
	"github.com/aa-nadim/go-agent-sdk/model"
)

type stubModel struct {
	last []message.Message
	out  string
}

func (s *stubModel) Generate(ctx context.Context, messages []message.Message, opts model.Options) (model.ChatResult, error) {
	s.last = messages
	return model.ChatResult{Text: s.out}, nil
}

func TestSimpleChain_Run(t *testing.T) {
	st := &stubModel{out: "MODEL"}
	c := &SimpleChain{
		Template:      "Say hi to {{.who}}.",
		SystemMessage: "Be concise.",
		Model:         st,
		Options:       model.Options{Model: "stub"},
		Parse: func(s string) (string, error) {
			return strings.TrimSpace(s), nil
		},
	}
	out, err := c.Run(context.Background(), map[string]any{"who": "Ada"})
	if err != nil {
		t.Fatal(err)
	}
	if out != "MODEL" {
		t.Fatalf("out = %q", out)
	}
	if len(st.last) != 2 || st.last[0].Role != message.RoleSystem || st.last[1].Content != "Say hi to Ada." {
		t.Fatalf("messages = %+v", st.last)
	}
}
