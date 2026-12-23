
package cli 

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"

	"harness/internal/conversations"
	"harness/internal/llm"
	"harness/internal/tools"
	"harness/internal/types"
)

const maxToolTurns = 10

type Loop struct {
	Provider llm.Provider
	Manager  *conversation.Manager
	Registry *tools.Registry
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
	if err := h.Manager.AddMessage(ctx, session.ID, sysPrompt, types.RoleSystem); err != nil {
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

		if err := h.Manager.AddMessage(ctx, session.ID, line, types.RoleUser); err != nil {
			fmt.Fprintf(out, "error: %v\n", err)
			continue
		}

		var toolDefs []types.ToolDefinition
		if h.Registry != nil {
			toolDefs = h.Registry.GetDefinitions()
		}

		for step := 0; step < maxToolTurns; step++ {
			msgs, err := h.Manager.GetMessages(ctx, session.ID)
			if err != nil {
				fmt.Fprintf(out, "error: %v\n", err)
				break
			}

			resp, err := h.Provider.Generate(ctx, llm.Request{
				Messages:        msgs,
				ToolDefinitions: toolDefs,
			})
			if err != nil {
				fmt.Fprintf(out, "error: %v\n", err)
				break
			}

			if len(resp.ToolCalls) == 0 {
				if err := h.Manager.AddMessage(ctx, session.ID, resp.Text, types.RoleLLM); err != nil {
					fmt.Fprintf(out, "error: %v\n", err)
					break
				}
				fmt.Fprintln(out, resp.Text)
				break
			}

			if err := h.Manager.AddToolCallMessage(ctx, session.ID, resp.Text, resp.ToolCalls); err != nil {
				fmt.Fprintf(out, "error: %v\n", err)
				break
			}

			results := h.executeToolCalls(ctx, resp.ToolCalls)
			if err := h.Manager.AddToolResultMessage(ctx, session.ID, results); err != nil {
				fmt.Fprintf(out, "error: %v\n", err)
				break
			}

			if step == maxToolTurns-1 {
				fmt.Fprintf(out, "error: reached max tool turns (%d)\n", maxToolTurns)
			}
		}
	}
}

func (h Loop) executeToolCalls(ctx context.Context, calls []types.ToolCall) []types.ToolResult {
	results := make([]types.ToolResult, 0, len(calls))
	for _, call := range calls {
		res := types.ToolResult{
			ToolCallID: call.ID,
			Name:       call.Name,
		}

		if h.Registry == nil {
			res.Result = marshalToolError(fmt.Errorf("tool registry not configured"))
			results = append(results, res)
			continue
		}

		tool, err := h.Registry.Get(call.Name)
		if err != nil {
			res.Result = marshalToolError(err)
			results = append(results, res)
			continue
		}

		output, err := tool.Execute(ctx, call.Arguments)
		if err != nil {
			res.Result = marshalToolError(err)
			results = append(results, res)
			continue
		}

		res.Result = output
		results = append(results, res)
	}
	return results
}

func marshalToolError(err error) json.RawMessage {
	b, _ := json.Marshal(map[string]string{"error": err.Error()})
	return b
}
