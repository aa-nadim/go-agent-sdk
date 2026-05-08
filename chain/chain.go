// Package chain provides a minimal linear composition: template → chat model → text.
package chain

import (
	"context"
	"fmt"

	"github.com/aa-nadim/go-agent-sdk/message"
	"github.com/aa-nadim/go-agent-sdk/model"
	"github.com/aa-nadim/go-agent-sdk/prompt"
)

// SimpleChain renders a text/template string, builds messages, and calls a ChatModel.
// Optional Parse transforms the assistant text before returning (e.g. trim JSON).
type SimpleChain struct {
	Template      string
	SystemMessage string
	Model         model.ChatModel
	Options       model.Options
	Parse         func(string) (string, error)
}

// Run renders Template with data, then Generate. If Parse is non-nil, it is applied to the model output.
func (s *SimpleChain) Run(ctx context.Context, data any) (string, error) {
	if s.Model == nil {
		return "", fmt.Errorf("chain: nil model")
	}
	rendered, err := prompt.Render(s.Template, data)
	if err != nil {
		return "", err
	}
	msgs := make([]message.Message, 0, 2)
	if s.SystemMessage != "" {
		msgs = append(msgs, message.Message{Role: message.RoleSystem, Content: s.SystemMessage})
	}
	msgs = append(msgs, message.Message{Role: message.RoleUser, Content: rendered})

	res, err := s.Model.Generate(ctx, msgs, s.Options)
	if err != nil {
		return "", err
	}
	out := res.Text
	if s.Parse != nil {
		return s.Parse(out)
	}
	return out, nil
}
