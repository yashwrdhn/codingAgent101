package llm

import(
	"context"
	"fmt"

	"google.golang.org/genai"
)

type GeminiProvider struct {
	client *genai.Client 
	defaultModel string
}

func NewGeminiProvider(client *genai.Client, defaultModel string) *GeminiProvider {
	return &GeminiProvider{
		client: client,
		defaultModel: defaultModel, 
	}
}

func (p *GeminiProvider) Generate(ctx context.Context, req Request) (Response, error){
	model := req.Model 
	if model == "" {
		model = p.defaultModel 
	}

	resp, err := p.client.Models.GenerateContent(ctx, model, genai.Text(req.Prompt), nil)
	if err != nil {
		return Response{}, fmt.Errorf("gemini generate content : %w", err)
	}

	return Response{
		Text: resp.Text(),
	}, nil
}