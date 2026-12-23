package cli

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"

	"harness/internal/conversations"
	"harness/internal/llm"
)

type fakeProvider struct {
	prompts []string
	fn      func(ctx context.Context, req llm.Request) (llm.Response, error)
}

func lastMessageContent(req llm.Request) string {
	if len(req.Messages) == 0 {
		return ""
	}
	return req.Messages[len(req.Messages)-1].Content
}

func (f *fakeProvider) Generate(ctx context.Context, req llm.Request) (llm.Response, error) {
	prompt := lastMessageContent(req)
	f.prompts = append(f.prompts, prompt)
	if f.fn != nil {
		return f.fn(ctx, req)
	}
	return llm.Response{Text: "echo: " + prompt}, nil
}

func newTestManager() *conversation.Manager {
	return conversation.NewManager(conversation.NewInMemoryRepository())
}

func TestLoopMissingProvider(t *testing.T) {
	loop := Loop{
		Manager: newTestManager(),
		In:      strings.NewReader("hello\n"),
		Out:     &bytes.Buffer{},
	}

	err := loop.Run(context.Background())
	if err == nil {
		t.Fatal("expected error for missing provider, got nil")
	}
	if !strings.Contains(err.Error(), "missing llm provider") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestLoopMissingManager(t *testing.T) {
	loop := Loop{
		Provider: &fakeProvider{},
		In:       strings.NewReader("hello\n"),
		Out:      &bytes.Buffer{},
	}

	err := loop.Run(context.Background())
	if err == nil {
		t.Fatal("expected error for missing manager, got nil")
	}
	if !strings.Contains(err.Error(), "missing conversation manager") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestLoopPromptsAndExit(t *testing.T) {
	for _, exitCmd := range []string{"exit", "quit"} {
		t.Run(exitCmd, func(t *testing.T) {
			in := strings.NewReader("hello\n   \nworld\n" + exitCmd + "\nignored\n")
			var out bytes.Buffer
			provider := &fakeProvider{}

			loop := Loop{
				Provider: provider,
				Manager:  newTestManager(),
				In:       in,
				Out:      &out,
			}

			if err := loop.Run(context.Background()); err != nil {
				t.Fatalf("Run returned error: %v", err)
			}

			if len(provider.prompts) != 2 || provider.prompts[0] != "hello" || provider.prompts[1] != "world" {
				t.Fatalf("unexpected prompts: %v", provider.prompts)
			}

			got := out.String()
			for _, want := range []string{"> ", "echo: hello\n", "echo: world\n"} {
				if !strings.Contains(got, want) {
					t.Errorf("output missing %q:\n%s", want, got)
				}
			}
			if strings.Contains(got, "ignored") {
				t.Errorf("input after %q should not be processed:\n%s", exitCmd, got)
			}
		})
	}
}

func TestLoopEOF(t *testing.T) {
	in := strings.NewReader("first\nsecond")
	var out bytes.Buffer
	provider := &fakeProvider{}

	loop := Loop{
		Provider: provider,
		Manager:  newTestManager(),
		In:       in,
		Out:      &out,
	}

	if err := loop.Run(context.Background()); err != nil {
		t.Fatalf("Run returned error on EOF: %v", err)
	}
	if len(provider.prompts) != 2 || provider.prompts[0] != "first" || provider.prompts[1] != "second" {
		t.Fatalf("unexpected prompts: %v", provider.prompts)
	}
}

func TestLoopProviderErrorContinues(t *testing.T) {
	in := strings.NewReader("fail\nok\nexit\n")
	var out bytes.Buffer
	provider := &fakeProvider{
		fn: func(ctx context.Context, req llm.Request) (llm.Response, error) {
			if lastMessageContent(req) == "fail" {
				return llm.Response{}, errors.New("boom")
			}
			return llm.Response{Text: "recovered"}, nil
		},
	}

	loop := Loop{
		Provider: provider,
		Manager:  newTestManager(),
		In:       in,
		Out:      &out,
	}

	if err := loop.Run(context.Background()); err != nil {
		t.Fatalf("Run returned error: %v", err)
	}

	got := out.String()
	if !strings.Contains(got, "error: boom\n") {
		t.Errorf("expected provider error in output:\n%s", got)
	}
	if !strings.Contains(got, "recovered\n") {
		t.Errorf("expected loop to continue after provider error:\n%s", got)
	}
}

func TestLoopContextCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	var out bytes.Buffer
	provider := &fakeProvider{}
	loop := Loop{
		Provider: provider,
		Manager:  newTestManager(),
		In:       strings.NewReader("hello\n"),
		Out:      &out,
	}

	err := loop.Run(ctx)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
	if len(provider.prompts) != 0 {
		t.Fatalf("expected no prompts sent when context is canceled, got %v", provider.prompts)
	}
}
