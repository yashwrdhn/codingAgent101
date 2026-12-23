package types

import "encoding/json"

type ToolDefinition struct {
	Name        string
	Description string
	Parameters  json.RawMessage
}

type ToolCall struct {
	ID               string
	Name             string
	Arguments        json.RawMessage
	ThoughtSignature []byte
}

type ToolResult struct {
	ToolCallID string
	Name       string
	Result     json.RawMessage
}
