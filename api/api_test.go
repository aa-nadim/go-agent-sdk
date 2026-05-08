package api

import (
	"context"
	"testing"

	"github.com/aa-nadim/go-agent-sdk/message"
	"github.com/aa-nadim/go-agent-sdk/model"
)

type stub struct{}

func (stub) Generate(ctx context.Context, messages []message.Message, opts model.Options) (model.ChatResult, error) {
	return model.ChatResult{Text: "ok"}, nil
}

func TestGenerate(t *testing.T) {
	res, err := Generate(context.Background(), stub{}, GenerateRequest{
		Messages: []message.Message{{Role: message.RoleUser, Content: "hi"}},
		Options:  model.Options{Model: "x"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.Result.Text != "ok" {
		t.Fatal(res.Result.Text)
	}
}
