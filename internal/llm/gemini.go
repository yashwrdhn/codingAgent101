package llm

import (
	"context"
	"fmt"
	"strings"

	"harness/internal/conversations"

	"google.golang.org/genai"
)

type GeminiProvider struct {
	client       *genai.Client
	defaultModel string
}

func NewGeminiProvider(client *genai.Client, defaultModel string) *GeminiProvider {
	return &GeminiProvider{
		client:       client,
		defaultModel: defaultModel,
	}
}

func (p *GeminiProvider) Generate(ctx context.Context, req Request) (Response, error) {
	if p.client == nil {
		return Response{}, fmt.Errorf("gemini client is nil")
	}

	model := req.Model
	if model == "" {
		model = p.defaultModel
	}

	contents, config, err := buildGenerateParams(req)
	if err != nil {
		return Response{}, err
	}

	resp, err := p.client.Models.GenerateContent(ctx, model, contents, config)
	if err != nil {
		return Response{}, fmt.Errorf("gemini generate content : %w", err)
	}

	return Response{
		Text: resp.Text(),
	}, nil
}

func buildGenerateParams(req Request) ([]*genai.Content, *genai.GenerateContentConfig, error) {
	if len(req.Messages) == 0 {
		if req.Prompt == "" {
			return nil, nil, fmt.Errorf("empty prompt and messages")
		}
		return genai.Text(req.Prompt), nil, nil
	}

	var contents []*genai.Content
	var systemParts []string

	for _, msg := range req.Messages {
		switch msg.Role {
		case conversation.RoleSystem:
			if msg.Content != "" {
				systemParts = append(systemParts, msg.Content)
			}
		case conversation.RoleUser:
			contents = append(contents, genai.NewContentFromText(msg.Content, genai.RoleUser))
		case conversation.RoleLLM:
			contents = append(contents, genai.NewContentFromText(msg.Content, genai.RoleModel))
		default:
			return nil, nil, fmt.Errorf("unsupported message role %q", msg.Role)
		}
	}

	var config *genai.GenerateContentConfig
	if len(systemParts) > 0 {
		config = &genai.GenerateContentConfig{
			SystemInstruction: genai.NewContentFromText(strings.Join(systemParts, "\n"), ""),
		}
	}

	if len(contents) == 0 {
		if req.Prompt == "" {
			return nil, nil, fmt.Errorf("no conversation messages provided")
		}
		contents = genai.Text(req.Prompt)
	}

	return contents, config, nil
}