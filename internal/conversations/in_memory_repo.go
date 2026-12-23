package conversation 

import (
	"context"
	"fmt"

	"harness/internal/types"

	"github.com/google/uuid"
)

type InMemoryRepository struct {
	Threads map[types.ThreadID]types.Thread
}

func NewInMemoryRepository() *InMemoryRepository {
	return &InMemoryRepository{
		Threads: make(map[types.ThreadID]types.Thread),
	}
}

func (r *InMemoryRepository) CreateThread(ctx context.Context, thread *types.Thread) (*types.Thread, error) {
	if thread == nil{
		return nil, fmt.Errorf("thread is required")
	}

	r.Threads[thread.ID] = *thread
	created := *thread 
	return &created, nil 
}

func (r *InMemoryRepository) GetThread(ctx context.Context, id types.ThreadID) (*types.Thread, error) {
	if id == types.ThreadID(uuid.Nil) {
		return nil, fmt.Errorf("thread id is null")
	}

	thread, ok := r.Threads[id]; 
	if !ok {
		return nil, fmt.Errorf("thread id %s not found", id)
	}  
	copied := thread 
	return &copied , nil
}

func (r *InMemoryRepository) AddMessage(ctx context.Context, msg *types.Message) error {

	if msg == nil{
		return fmt.Errorf("message is required")
	}

	thread, ok := r.Threads[msg.ThreadID]
	if !ok { 
		return fmt.Errorf("thread id %s not found", msg.ThreadID)
	} 
	
	msg.SequenceID = int64(len(thread.Messages) + 1)
	thread.Messages = append(thread.Messages, *msg)	
	r.Threads[msg.ThreadID] = thread 
	return nil 
} 


func (r *InMemoryRepository) GetMessages(ctx context.Context, threadID types.ThreadID) ([]types.Message, error) {
	if threadID == types.ThreadID(uuid.Nil) {
		return nil, fmt.Errorf("Thread ID %s is required", threadID)
	}
	thread, ok := r.Threads[threadID]
	if !ok {
		return nil, fmt.Errorf("Thread ID %s not found in store", threadID)
	}
	msgs := make([]types.Message, len(thread.Messages))
	copy(msgs, thread.Messages)
	return msgs, nil
}

