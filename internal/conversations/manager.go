package conversation 

import (
	"context"
	"fmt"
	"time"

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

func (m *Manager) CreateThread(ctx context.Context, title string) (*Thread, error) {
	if m.repo == nil {
		return nil, fmt.Errorf("repository not found")
	}
	now := time.Now()
	thread := &Thread{
		ID:        ThreadID(uuid.New()),
		Title:     title,
		Messages:  []Message{},
		CreatedAt: now,
		UpdatedAt: now,
	}
	return m.repo.CreateThread(ctx, thread)
}

func (m *Manager) GetThread(ctx context.Context, threadID ThreadID) (*Thread, error) {
	if m.repo == nil { 
		return nil, fmt.Errorf("repository not found")
	}
	return m.repo.GetThread(ctx, threadID)
}

func (m *Manager) AddMessage(ctx context.Context, threadID ThreadID, content string, role Role) error {
	if m.repo == nil {
		return fmt.Errorf("repository not found")
	}
	now := time.Now()
	msg := &Message{
		ID: uuid.New(),
		ThreadID: threadID,
		Role: role,
		CreatedAt: now,
		Content: content,
	}

	return m.repo.AddMessage(ctx, msg)
}



func (m *Manager) GetMessages(ctx context.Context, threadID ThreadID) ([]Message, error){ 
	if m.repo == nil{
		return nil, fmt.Errorf("repository not found")
	}
	return m.repo.GetMessages(ctx, threadID)
}
