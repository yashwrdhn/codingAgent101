package cli

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"strings"
	"testing"
)

type fakeHandler struct {
	turns   []string
	clears  int
	runFunc func(ctx context.Context, input string) error
	out     io.Writer
}

func (f *fakeHandler) RunTurn(ctx context.Context, input string) error {
	f.turns = append(f.turns, input)
	if f.runFunc != nil {
		return f.runFunc(ctx, input)
	}
	fmt.Fprintf(f.out, "echo: %s\n", input)
	return nil
}

func (f *fakeHandler) Clear() {
	f.clears++
}

func TestREPLBasicCommands(t *testing.T) {
	in := strings.NewReader("hello\n\n/clear\nworld\n/exit\nignored\n")
	var out bytes.Buffer
	h := &fakeHandler{out: &out}

	repl := NewREPL(in, &out, h, "/work/repo")
	if err := repl.Run(context.Background()); err != nil {
		t.Fatalf("Run returned error: %v", err)
	}

	if len(h.turns) != 2 || h.turns[0] != "hello" || h.turns[1] != "world" {
		t.Fatalf("unexpected turns: %v", h.turns)
	}
	if h.clears != 1 {
		t.Fatalf("expected 1 clear, got %d", h.clears)
	}
	got := out.String()
	for _, want := range []string{"harness (/work/repo)", "echo: hello", "Session cleared.", "echo: world"} {
		if !strings.Contains(got, want) {
			t.Errorf("output missing %q:\n%s", want, got)
		}
	}
}

func TestREPLCancelActiveTurn(t *testing.T) {
	in := strings.NewReader("slow\nafter\n/exit\n")
	var out bytes.Buffer

	started := make(chan struct{})
	h := &fakeHandler{out: &out}
	h.runFunc = func(ctx context.Context, input string) error {
		if input == "slow" {
			close(started)
			<-ctx.Done()
			return ctx.Err()
		}
		fmt.Fprintf(&out, "echo: %s\n", input)
		return nil
	}

	repl := NewREPL(in, &out, h, "/work/repo")

	done := make(chan error, 1)
	go func() {
		done <- repl.Run(context.Background())
	}()

	<-started
	if !repl.CancelTurn() {
		t.Fatal("expected CancelTurn to return true for active turn")
	}

	if err := <-done; err != nil {
		t.Fatalf("Run returned error: %v", err)
	}

	got := out.String()
	if !strings.Contains(got, "[turn canceled]") {
		t.Errorf("expected cancellation message in output:\n%s", got)
	}
	if !strings.Contains(got, "echo: after") {
		t.Errorf("expected REPL to continue after canceled turn:\n%s", got)
	}
}

func TestREPLCancelIdleContext(t *testing.T) {
	pr, pw := io.Pipe()
	defer pw.Close()

	var out bytes.Buffer
	h := &fakeHandler{out: &out}
	repl := NewREPL(pr, &out, h, "/work/repo")

	if repl.CancelTurn() {
		t.Fatal("expected CancelTurn to return false when idle")
	}

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		done <- repl.Run(ctx)
	}()

	cancel()
	if err := <-done; err != nil {
		t.Fatalf("Run returned error: %v", err)
	}
}
