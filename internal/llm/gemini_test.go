package llm

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"harness/internal/types"

	"google.golang.org/genai"
)

func TestBuildGenerateParamsMultiTurnWithSystem(t *testing.T) {
	req := Request{
		Messages: []types.Message{
			{Role: types.RoleSystem, Content: "be wise"},
			{Role: types.RoleUser, Content: "my name is Alice"},
			{Role: types.RoleLLM, Content: "Nice to meet you, Alice."},
			{Role: types.RoleUser, Content: "what is my name?"},
		},
	}

	contents, cfg, err := buildGenerateParams(req)
	if err != nil {
		t.Fatalf("buildGenerateParams returned error: %v", err)
	}

	if cfg == nil || cfg.SystemInstruction == nil {
		t.Fatalf("expected SystemInstruction to be set, got %#v", cfg)
	}
	if len(cfg.SystemInstruction.Parts) != 1 || cfg.SystemInstruction.Parts[0].Text != "be wise" {
		t.Fatalf("unexpected SystemInstruction parts: %#v", cfg.SystemInstruction.Parts)
	}

	if len(contents) != 3 {
		t.Fatalf("expected 3 conversation contents, got %d", len(contents))
	}

	want := []struct {
		role string
		text string
	}{
		{role: genai.RoleUser, text: "my name is Alice"},
		{role: genai.RoleModel, text: "Nice to meet you, Alice."},
		{role: genai.RoleUser, text: "what is my name?"},
	}

	for i, w := range want {
		if contents[i].Role != w.role {
			t.Errorf("contents[%d].Role = %q, want %q", i, contents[i].Role, w.role)
		}
		if len(contents[i].Parts) != 1 || contents[i].Parts[0].Text != w.text {
			t.Errorf("contents[%d].Parts = %#v, want text %q", i, contents[i].Parts, w.text)
		}
	}
}

func TestBuildGenerateParamsErrors(t *testing.T) {
	t.Run("empty messages", func(t *testing.T) {
		if _, _, err := buildGenerateParams(Request{}); err == nil {
			t.Fatal("expected error for empty request, got nil")
		}
	})

	t.Run("unsupported role", func(t *testing.T) {
		_, _, err := buildGenerateParams(Request{
			Messages: []types.Message{
				{Role: types.Role("unknown"), Content: "hi"},
			},
		})
		if err == nil || !strings.Contains(err.Error(), "unsupported message role") {
			t.Fatalf("expected unsupported role error, got %v", err)
		}
	})

	t.Run("system message only", func(t *testing.T) {
		_, _, err := buildGenerateParams(Request{
			Messages: []types.Message{
				{Role: types.RoleSystem, Content: "be wise"},
			},
		})
		if err == nil {
			t.Fatal("expected error when only system message is provided, got nil")
		}
	})
}

func TestGeminiProviderNilClient(t *testing.T) {
	p := NewGeminiProvider(nil, "gemini-2.5-flash")
	req := Request{
		Messages: []types.Message{
			{Role: types.RoleUser, Content: "hi"},
		},
	}
	if _, err := p.Generate(context.Background(), req); err == nil {
		t.Fatal("expected error for nil client, got nil")
	}
}

func TestBuildGenerateParamsWithTools(t *testing.T) {
	req := Request{
		Messages: []types.Message{
			{Role: types.RoleUser, Content: "read go.mod"},
		},
		ToolDefinitions: []types.ToolDefinition{
			{
				Name:        "read_file",
				Description: "Read the contents of a file.",
				Parameters:  json.RawMessage(`{"type":"object","properties":{"path":{"type":"string"}},"required":["path"]}`),
			},
		},
	}

	_, cfg, err := buildGenerateParams(req)
	if err != nil {
		t.Fatalf("buildGenerateParams returned error: %v", err)
	}
	if cfg == nil || len(cfg.Tools) != 1 || len(cfg.Tools[0].FunctionDeclarations) != 1 {
		t.Fatalf("expected 1 tool with 1 function declaration, got %#v", cfg)
	}
	decl := cfg.Tools[0].FunctionDeclarations[0]
	if decl.Name != "read_file" || decl.Description != "Read the contents of a file." {
		t.Fatalf("unexpected declaration: %#v", decl)
	}
	if decl.ParametersJsonSchema == nil {
		t.Fatal("expected ParametersJsonSchema to be populated")
	}
}

func TestBuildGenerateParamsInvalidToolSchema(t *testing.T) {
	req := Request{
		Messages: []types.Message{
			{Role: types.RoleUser, Content: "hi"},
		},
		ToolDefinitions: []types.ToolDefinition{
			{
				Name:       "bad_tool",
				Parameters: json.RawMessage(`{invalid`),
			},
		},
	}

	if _, _, err := buildGenerateParams(req); err == nil {
		t.Fatal("expected error for invalid tool schema, got nil")
	}
}

func TestExtractResponseWithToolCallAndThoughtSignature(t *testing.T) {
	sig := []byte("sig-123")
	resp, err := extractResponse(&genai.GenerateContentResponse{
		Candidates: []*genai.Candidate{
			{
				Content: &genai.Content{
					Role: genai.RoleModel,
					Parts: []*genai.Part{
						{
							FunctionCall: &genai.FunctionCall{
								ID:   "call-1",
								Name: "read_file",
								Args: map[string]any{"path": "go.mod"},
							},
							ThoughtSignature: sig,
						},
					},
				},
			},
		},
	})
	if err != nil {
		t.Fatalf("extractResponse returned error: %v", err)
	}
	if resp.Text != "" {
		t.Fatalf("expected empty text, got %q", resp.Text)
	}
	if len(resp.ToolCalls) != 1 {
		t.Fatalf("expected 1 tool call, got %d", len(resp.ToolCalls))
	}
	tc := resp.ToolCalls[0]
	if tc.ID != "call-1" || tc.Name != "read_file" || string(tc.Arguments) != `{"path":"go.mod"}` || string(tc.ThoughtSignature) != "sig-123" {
		t.Fatalf("unexpected tool call: %+v", tc)
	}
}

func TestBuildGenerateParamsToolCallAndResultRoundTrip(t *testing.T) {
	req := Request{
		Messages: []types.Message{
			{Role: types.RoleUser, Content: "read notes.txt"},
			{
				Role: types.RoleLLM,
				ToolCalls: []types.ToolCall{
					{
						ID:               "call-1",
						Name:             "read_file",
						Arguments:        json.RawMessage(`{"path":"notes.txt"}`),
						ThoughtSignature: []byte("sig-abc"),
					},
				},
			},
			{
				Role: types.RoleTool,
				ToolResults: []types.ToolResult{
					{
						ToolCallID: "call-1",
						Name:       "read_file",
						Result:     json.RawMessage(`{"content":"hello from notes"}`),
					},
				},
			},
		},
	}

	contents, _, err := buildGenerateParams(req)
	if err != nil {
		t.Fatalf("buildGenerateParams returned error: %v", err)
	}
	if len(contents) != 3 {
		t.Fatalf("expected 3 contents, got %d", len(contents))
	}

	// Model function call turn
	fcPart := contents[1].Parts[0]
	if contents[1].Role != genai.RoleModel || fcPart.FunctionCall == nil {
		t.Fatalf("expected model FunctionCall part, got %#v", contents[1])
	}
	if fcPart.FunctionCall.ID != "call-1" || fcPart.FunctionCall.Name != "read_file" || fcPart.FunctionCall.Args["path"] != "notes.txt" {
		t.Fatalf("unexpected FunctionCall: %#v", fcPart.FunctionCall)
	}
	if string(fcPart.ThoughtSignature) != "sig-abc" {
		t.Fatalf("expected ThoughtSignature %q, got %q", "sig-abc", string(fcPart.ThoughtSignature))
	}

	// Tool function response turn
	frPart := contents[2].Parts[0]
	if contents[2].Role != genai.RoleUser || frPart.FunctionResponse == nil {
		t.Fatalf("expected user FunctionResponse part, got %#v", contents[2])
	}
	if frPart.FunctionResponse.ID != "call-1" || frPart.FunctionResponse.Name != "read_file" || frPart.FunctionResponse.Response["content"] != "hello from notes" {
		t.Fatalf("unexpected FunctionResponse: %#v", frPart.FunctionResponse)
	}
}
