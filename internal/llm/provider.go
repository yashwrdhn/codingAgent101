package llm

import "context"

type Provider interface {
	Generate(ctx context.Context, req Request) (Response, error)
}

type Request struct {
	Prompt string
	Model  string
}

type Response struct {
	Text string
}