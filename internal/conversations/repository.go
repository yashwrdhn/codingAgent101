package conversation

import (
	"context"

	"harness/internal/types"
)

type Repository interface {
	CreateThread(ctx context.Context, thread *types.Thread) (*types.Thread, error)
	GetThread(ctx context.Context, id types.ThreadID) (*types.Thread, error)

	AddMessage(ctx context.Context, msg *types.Message) error
	GetMessages(ctx context.Context, threadID types.ThreadID) ([]types.Message, error)

	// UpdateThread(ctx context.Context, thread *types.Thread) error
}
