package tools

import (
	"context"
	"encoding/json"

	"harness/internal/types"
)

type Tool interface {
	Definition() types.ToolDefinition	
	Execute(ctx context.Context, args json.RawMessage) (json.RawMessage, error)
}