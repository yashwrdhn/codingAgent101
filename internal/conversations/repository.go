package conversation

import (
	"context"
)

type Repository interface {
	CreateThread(ctx context.Context, thread *Thread) (*Thread, error)
	GetThread(ctx context.Context, id ThreadID) (*Thread, error)

	AddMessage(ctx context.Context, msg *Message) error
	GetMessages(ctx context.Context, threadID ThreadID) ([]Message, error)

	// UpdateThread(ctx context.Context, thread *Thread) error
}
