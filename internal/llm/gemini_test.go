package llm

import (
	"context"
	"strings"
	"testing"

	"harness/internal/conversations"

	"google.golang.org/genai"
)

func TestBuildGenerateParamsMultiTurnWithSystem(t *testing.T) {
	req := Request{
		Prompt: "what is my name?",
		Messages: []conversation.Message{
			{Role: conversation.RoleSystem, Content: "be wise"},
			{Role: conversation.RoleUser, Content: "my name is Alice"},
			{Role: conversation.RoleLLM, Content: "Nice to meet you, Alice."},
			{Role: conversation.RoleUser, Content: "what is my name?"},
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

func TestBuildGenerateParamsPromptFallback(t *testing.T) {
	contents, cfg, err := buildGenerateParams(Request{Prompt: "hello"})
	if err != nil {
		t.Fatalf("buildGenerateParams returned error: %v", err)
	}
	if cfg != nil {
		t.Fatalf("expected nil config when no system message, got %#v", cfg)
	}
	if len(contents) != 1 || len(contents[0].Parts) != 1 || contents[0].Parts[0].Text != "hello" {
		t.Fatalf("unexpected contents: %#v", contents)
	}
}

func TestBuildGenerateParamsErrors(t *testing.T) {
	t.Run("empty prompt and messages", func(t *testing.T) {
		if _, _, err := buildGenerateParams(Request{}); err == nil {
			t.Fatal("expected error for empty request, got nil")
		}
	})

	t.Run("unsupported role", func(t *testing.T) {
		_, _, err := buildGenerateParams(Request{
			Messages: []conversation.Message{
				{Role: conversation.Role("unknown"), Content: "hi"},
			},
		})
		if err == nil || !strings.Contains(err.Error(), "unsupported message role") {
			t.Fatalf("expected unsupported role error, got %v", err)
		}
	})

	t.Run("system message only without prompt", func(t *testing.T) {
		_, _, err := buildGenerateParams(Request{
			Messages: []conversation.Message{
				{Role: conversation.RoleSystem, Content: "be wise"},
			},
		})
		if err == nil {
			t.Fatal("expected error when only system message is provided without prompt, got nil")
		}
	})
}

func TestGeminiProviderNilClient(t *testing.T) {
	p := NewGeminiProvider(nil, "gemini-2.5-flash")
	if _, err := p.Generate(context.Background(), Request{Prompt: "hi"}); err == nil {
		t.Fatal("expected error for nil client, got nil")
	}
}
