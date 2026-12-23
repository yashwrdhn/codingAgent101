package llm

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"

	"harness/internal/types"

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

	if slog.Default().Enabled(ctx, slog.LevelDebug) {
		logJSON(ctx, "gemini request", map[string]any{
			"model":    model,
			"contents": contents,
			"config":   config,
		})
	}

	resp, err := p.client.Models.GenerateContent(ctx, model, contents, config)
	if err != nil {
		return Response{}, fmt.Errorf("gemini generate content : %w", err)
	}

	if slog.Default().Enabled(ctx, slog.LevelDebug) {
		logJSON(ctx, "gemini raw response", resp)
	}

	return extractResponse(resp)
}

func buildGenerateParams(req Request) ([]*genai.Content, *genai.GenerateContentConfig, error) {
	if len(req.Messages) == 0 {
		return nil, nil, fmt.Errorf("no messages provided")
	}

	var contents []*genai.Content
	var systemParts []string

	for _, msg := range req.Messages {
		switch msg.Role {
		case types.RoleSystem:
			if msg.Content != "" {
				systemParts = append(systemParts, msg.Content)
			}
		case types.RoleUser:
			contents = append(contents, genai.NewContentFromText(msg.Content, genai.RoleUser))
		case types.RoleLLM:
			content, err := buildModelContent(msg)
			if err != nil {
				return nil, nil, err
			}
			contents = append(contents, content)
		case types.RoleTool:
			content, err := buildToolResultContent(msg)
			if err != nil {
				return nil, nil, err
			}
			contents = append(contents, content)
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

	if len(req.ToolDefinitions) > 0 {
		decls := make([]*genai.FunctionDeclaration, 0, len(req.ToolDefinitions))
		for _, td := range req.ToolDefinitions {
			decl := &genai.FunctionDeclaration{
				Name:        td.Name,
				Description: td.Description,
			}
			if len(td.Parameters) > 0 {
				var schema any
				if err := json.Unmarshal(td.Parameters, &schema); err != nil {
					return nil, nil, fmt.Errorf("invalid parameters schema for tool %q: %w", td.Name, err)
				}
				decl.ParametersJsonSchema = schema
			}
			decls = append(decls, decl)
		}
		if config == nil {
			config = &genai.GenerateContentConfig{}
		}
		config.Tools = []*genai.Tool{{FunctionDeclarations: decls}}
	}

	if len(contents) == 0 {
		return nil, nil, fmt.Errorf("no conversation messages provided")
	}

	return contents, config, nil
}

func buildModelContent(msg types.Message) (*genai.Content, error) {
	var parts []*genai.Part
	if msg.Content != "" {
		parts = append(parts, genai.NewPartFromText(msg.Content))
	}
	for _, tc := range msg.ToolCalls {
		var args map[string]any
		if len(tc.Arguments) > 0 {
			if err := json.Unmarshal(tc.Arguments, &args); err != nil {
				return nil, fmt.Errorf("unmarshal tool call %q args: %w", tc.Name, err)
			}
		}
		parts = append(parts, &genai.Part{
			FunctionCall: &genai.FunctionCall{
				ID:   tc.ID,
				Name: tc.Name,
				Args: args,
			},
			ThoughtSignature: tc.ThoughtSignature,
		})
	}
	if len(parts) == 0 {
		parts = append(parts, genai.NewPartFromText(""))
	}
	return &genai.Content{
		Role:  genai.RoleModel,
		Parts: parts,
	}, nil
}

func buildToolResultContent(msg types.Message) (*genai.Content, error) {
	parts := make([]*genai.Part, 0, len(msg.ToolResults))
	for _, tr := range msg.ToolResults {
		var respMap map[string]any
		if len(tr.Result) > 0 {
			if err := json.Unmarshal(tr.Result, &respMap); err != nil {
				respMap = map[string]any{"output": string(tr.Result)}
			}
		}
		if respMap == nil {
			respMap = map[string]any{}
		}
		parts = append(parts, &genai.Part{
			FunctionResponse: &genai.FunctionResponse{
				ID:       tr.ToolCallID,
				Name:     tr.Name,
				Response: respMap,
			},
		})
	}
	return &genai.Content{
		Role:  genai.RoleUser,
		Parts: parts,
	}, nil
}

func extractResponse(resp *genai.GenerateContentResponse) (Response, error) {
	if resp == nil || len(resp.Candidates) == 0 || resp.Candidates[0].Content == nil {
		return Response{}, nil
	}

	var textParts []string
	var toolCalls []types.ToolCall

	for _, part := range resp.Candidates[0].Content.Parts {
		if part == nil {
			continue
		}
		if part.FunctionCall != nil {
			args, err := json.Marshal(part.FunctionCall.Args)
			if err != nil {
				return Response{}, fmt.Errorf("marshal tool call %q args: %w", part.FunctionCall.Name, err)
			}
			toolCalls = append(toolCalls, types.ToolCall{
				ID:               part.FunctionCall.ID,
				Name:             part.FunctionCall.Name,
				Arguments:        args,
				ThoughtSignature: part.ThoughtSignature,
			})
			continue
		}
		if !part.Thought && part.Text != "" {
			textParts = append(textParts, part.Text)
		}
	}

	return Response{
		Text:      strings.Join(textParts, ""),
		ToolCalls: toolCalls,
	}, nil
}

func logJSON(ctx context.Context, label string, v any) {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		slog.DebugContext(ctx, label, "marshal_error", err)
		return
	}
	slog.DebugContext(ctx, label+"\n"+string(b))
}