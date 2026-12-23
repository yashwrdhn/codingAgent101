package conversation 

import (
	"context"
	"fmt"
	"time"

	"harness/internal/types"

	"github.com/google/uuid"
)

type Manager struct {
	repo Repository
}

func NewManager(repo Repository) *Manager {
	return &Manager{
		repo: repo,
	}
}

func (m *Manager) CreateThread(ctx context.Context, title string) (*types.Thread, error) {
	if m.repo == nil {
		return nil, fmt.Errorf("repository not found")
	}
	now := time.Now()
	thread := &types.Thread{
		ID:        types.ThreadID(uuid.New()),
		Title:     title,
		Messages:  []types.Message{},
		CreatedAt: now,
		UpdatedAt: now,
	}
	return m.repo.CreateThread(ctx, thread)
}

func (m *Manager) GetThread(ctx context.Context, threadID types.ThreadID) (*types.Thread, error) {
	if m.repo == nil { 
		return nil, fmt.Errorf("repository not found")
	}
	return m.repo.GetThread(ctx, threadID)
}

func (m *Manager) AddMessage(ctx context.Context, threadID types.ThreadID, content string, role types.Role) error {
	if m.repo == nil {
		return fmt.Errorf("repository not found")
	}
	now := time.Now()
	msg := &types.Message{
		ID: uuid.New(),
		ThreadID: threadID,
		Role: role,
		CreatedAt: now,
		Content: content,
	}

	return m.repo.AddMessage(ctx, msg)
}

func (m *Manager) AddToolCallMessage(ctx context.Context, threadID types.ThreadID, content string, calls []types.ToolCall) error {
	if m.repo == nil {
		return fmt.Errorf("repository not found")
	}
	msg := &types.Message{
		ID:        uuid.New(),
		ThreadID:  threadID,
		Role:      types.RoleLLM,
		CreatedAt: time.Now(),
		Content:   content,
		ToolCalls: calls,
	}
	return m.repo.AddMessage(ctx, msg)
}

func (m *Manager) AddToolResultMessage(ctx context.Context, threadID types.ThreadID, results []types.ToolResult) error {
	if m.repo == nil {
		return fmt.Errorf("repository not found")
	}
	msg := &types.Message{
		ID:          uuid.New(),
		ThreadID:    threadID,
		Role:        types.RoleTool,
		CreatedAt:   time.Now(),
		ToolResults: results,
	}
	return m.repo.AddMessage(ctx, msg)
}



func (m *Manager) GetMessages(ctx context.Context, threadID types.ThreadID) ([]types.Message, error){ 
	if m.repo == nil{
		return nil, fmt.Errorf("repository not found")
	}
	return m.repo.GetMessages(ctx, threadID)
}
