package llm

import (
	"context"

	"harness/internal/conversations"
)

type Provider interface {
	Generate(ctx context.Context, req Request) (Response, error)
}

type Request struct {
	Prompt   string
	Model    string
	Messages []conversation.Message
}

type Response struct {
	Text string
}