
package cli 

import (
	"bufio"
	"strings"
	"os"
	"fmt"
	"context"
	"io"

	"harness/internal/conversations"
	"harness/internal/llm"
)

type Loop struct {
	Provider llm.Provider
	Manager  *conversation.Manager
	In       io.Reader
	Out      io.Writer
}

func (h Loop) Run(ctx context.Context) error { 

	fmt.Println("in repl")

	if h.Provider == nil {
		return fmt.Errorf("missing llm provider")
	}
	if h.Manager == nil {
		return fmt.Errorf("missing conversation manager")
	}

	in := h.In
	if in == nil {
		in = os.Stdin
	}

	out := h.Out
	if out == nil {
		out = os.Stdout
	}
	
	scanner := bufio.NewScanner(in)

	session, err := h.Manager.CreateThread(ctx, "hello welcome to the world baby")
	if err != nil {
		return fmt.Errorf("unable to create a session: %w", err)
	}

	sysPrompt := "be wise"
	if err := h.Manager.AddMessage(ctx, session.ID, sysPrompt, conversation.RoleSystem); err != nil {
		return fmt.Errorf("unable to set system prompt: %w", err)
	}

	for {
		if err := ctx.Err(); err != nil {
			return err
		}

		fmt.Fprintf(out, "> ")
		if !scanner.Scan(){
			if err := scanner.Err(); err != nil {
				return fmt.Errorf("read input: %w", err)
			}
			return nil
		}
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		if line == "exit" || line == "quit" {
			return nil
		}

		if err := h.Manager.AddMessage(ctx, session.ID, line, conversation.RoleUser); err != nil {
			fmt.Fprintf(out, "error: %v\n", err)
			continue
		}

		msgs, err := h.Manager.GetMessages(ctx, session.ID)
		if err != nil {
			fmt.Fprintf(out, "error: %v\n", err)
			continue
		}

		resp, err := h.Provider.Generate(ctx, llm.Request{
			Prompt: line,
			Messages: msgs,
		})
		if err != nil {
			fmt.Fprintf(out, "error: %v\n", err)
			continue
		}

		if err := h.Manager.AddMessage(ctx, session.ID, resp.Text, conversation.RoleLLM); err != nil {
			fmt.Fprintf(out, "error: %v\n", err)
			continue
		}

		fmt.Fprintln(out, resp.Text)
	}
}
