package llm

import (
	"context"

	"harness/internal/types"
)

type Provider interface {
	Generate(ctx context.Context, req Request) (Response, error)
}

type Request struct {
	Model           string
	Messages        []types.Message
	ToolDefinitions []types.ToolDefinition
}

type Response struct {
	Text      string
	ToolCalls []types.ToolCall
}