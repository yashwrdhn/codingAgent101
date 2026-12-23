package types

import (
	"time"

	"github.com/google/uuid"
)

type ThreadID uuid.UUID

type Role string

const (
	RoleUser   Role = "user"
	RoleLLM    Role = "llm"
	RoleSystem Role = "system"
	RoleTool   Role = "tool"
)

type Message struct {
	ID          uuid.UUID
	ThreadID    ThreadID
	SequenceID  int64
	Role        Role
	Content     string
	ToolCalls   []ToolCall
	ToolResults []ToolResult
	CreatedAt   time.Time
}

type Thread struct {
	ID        ThreadID
	Title     string
	Messages  []Message
	CreatedAt time.Time
	UpdatedAt time.Time
}
