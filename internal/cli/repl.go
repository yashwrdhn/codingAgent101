
package cli 

import (
	"bufio"
	"strings"
	"os"
	"fmt"
	"context"
	"io"

	"harness/internal/llm"
)

type Loop struct{
	Provider llm.Provider
	In io.Reader
	Out io.Writer 
}

func (h Loop) Run(ctx context.Context) error { 

	fmt.Println("in repl")

	if h.Provider == nil {
		return fmt.Errorf("missing llm provider")
	}

	in := h.In
	if in == nil {
		in = os.Stdin
	}

	out := h.Out
	if out == nil {
		out = os.Stdout
	}
	
	scanner := bufio.NewScanner(os.Stdin)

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

		resp, err := h.Provider.Generate(ctx, llm.Request{
			Prompt: line,
		})
		if err != nil {
			fmt.Fprintf(out, "error: %v\n", err)
			continue
		}

		fmt.Fprintln(out, resp.Text)
	}
	
}

