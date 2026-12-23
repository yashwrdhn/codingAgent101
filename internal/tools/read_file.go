package tools 

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"harness/internal/types"
)

type ReadFileTool struct{}

type ReadFileArgs struct{
	Path string `json:"path"`
}

func NewReadFileTool() *ReadFileTool {
	return &ReadFileTool{}
}


func (t *ReadFileTool) Execute(ctx context.Context, args json.RawMessage) (json.RawMessage, error) {
	var input ReadFileArgs
	if err := json.Unmarshal(args, &input); err != nil {
		return nil, err
	}
	if input.Path == "" {
		return nil, fmt.Errorf("path is required")
	}

	data, err := os.ReadFile(input.Path)
	if err != nil {
		return nil, fmt.Errorf("read file %q: %w", input.Path, err)
	}
	return json.Marshal(map[string]string{"content": string(data)})
}


func (t *ReadFileTool) Definition() types.ToolDefinition {
    return types.ToolDefinition{
        Name:        "read_file",
        Description: "Read the contents of a file.",
        Parameters: json.RawMessage(`{
            "type": "object",
            "properties": {
                "path": {
                    "type": "string",
                    "description": "Path of the file to read"
                }
            },
            "required": ["path"]
        }`),
    }
}