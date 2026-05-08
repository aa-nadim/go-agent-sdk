package api_test

import (
	"context"
	"fmt"

	"github.com/aa-nadim/go-agent-sdk/api"
	"github.com/aa-nadim/go-agent-sdk/message"
	"github.com/aa-nadim/go-agent-sdk/model"
)

type noopModel struct{}

func (noopModel) Generate(ctx context.Context, messages []message.Message, opts model.Options) (model.ChatResult, error) {
	return model.ChatResult{Text: "ok"}, nil
}

func ExampleGenerate() {
	res, err := api.Generate(context.Background(), noopModel{}, api.GenerateRequest{
		Messages: []message.Message{{Role: message.RoleUser, Content: "hi"}},
		Options:  model.Options{Model: "dummy"},
	})
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(res.Result.Text)
	// Output: ok
}
