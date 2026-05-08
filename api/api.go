// Package api defines stable request/response structs for calling models (the “API layer”).
package api

import (
	"context"

	"github.com/aa-nadim/go-agent-sdk/message"
	"github.com/aa-nadim/go-agent-sdk/model"
)

// GenerateRequest bundles everything needed for one ChatModel.Generate call.
type GenerateRequest struct {
	Messages []message.Message
	Options  model.Options
}

// GenerateResponse bundles the result of one generation.
type GenerateResponse struct {
	Result model.ChatResult
}

// Generate executes m.Generate using Messages and Options from req.
func Generate(ctx context.Context, m model.ChatModel, req GenerateRequest) (GenerateResponse, error) {
	res, err := m.Generate(ctx, req.Messages, req.Options)
	if err != nil {
		return GenerateResponse{}, err
	}
	return GenerateResponse{Result: res}, nil
}
