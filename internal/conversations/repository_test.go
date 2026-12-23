package conversation

import (
	"context"
	"testing"

	"harness/internal/types"

	"github.com/google/uuid"
)

func TestNilInputsAndMissingThreads(t *testing.T) {
	ctx := context.Background()
	repo := NewInMemoryRepository()
	mgr := NewManager(repo)

	t.Run("nil repository on manager", func(t *testing.T) {
		nilMgr := NewManager(nil)

		if _, err := nilMgr.CreateThread(ctx, "nil repo"); err == nil {
			t.Fatal("expected error for nil repository on CreateThread, got nil")
		}
		if _, err := nilMgr.GetThread(ctx, types.ThreadID(uuid.New())); err == nil {
			t.Fatal("expected error for nil repository on GetThread, got nil")
		}
		if err := nilMgr.AddMessage(ctx, types.ThreadID(uuid.New()), "hi", types.RoleUser); err == nil {
			t.Fatal("expected error for nil repository on AddMessage, got nil")
		}
		if _, err := nilMgr.GetMessages(ctx, types.ThreadID(uuid.New())); err == nil {
			t.Fatal("expected error for nil repository on GetMessages, got nil")
		}
	})

	t.Run("nil structs and zero IDs", func(t *testing.T) {
		if _, err := repo.CreateThread(ctx, nil); err == nil {
			t.Fatal("expected error for nil thread, got nil")
		}
		if _, err := repo.GetThread(ctx, types.ThreadID(uuid.Nil)); err == nil {
			t.Fatal("expected error for zero ThreadID on GetThread, got nil")
		}
		if err := repo.AddMessage(ctx, nil); err == nil {
			t.Fatal("expected error for nil message, got nil")
		}
		if _, err := repo.GetMessages(ctx, types.ThreadID(uuid.Nil)); err == nil {
			t.Fatal("expected error for zero ThreadID on GetMessages, got nil")
		}
	})

	t.Run("missing thread", func(t *testing.T) {
		missingID := types.ThreadID(uuid.New())

		if _, err := mgr.GetThread(ctx, missingID); err == nil {
			t.Fatalf("expected error for missing thread %s on GetThread, got nil", missingID)
		}
		if err := mgr.AddMessage(ctx, missingID, "orphan", types.RoleUser); err == nil {
			t.Fatalf("expected error for missing thread %s on AddMessage, got nil", missingID)
		}
		if _, err := mgr.GetMessages(ctx, missingID); err == nil {
			t.Fatalf("expected error for missing thread %s on GetMessages, got nil", missingID)
		}
	})
}

func TestSliceIsolation(t *testing.T) {
	ctx := context.Background()
	repo := NewInMemoryRepository()
	mgr := NewManager(repo)

	created, err := mgr.CreateThread(ctx, "initial")
	if err != nil {
		t.Fatalf("CreateThread failed: %v", err)
	}

	if err := mgr.AddMessage(ctx, created.ID, "first message", types.RoleUser); err != nil {
		t.Fatalf("AddMessage failed: %v", err)
	}

	gotMsgs, err := mgr.GetMessages(ctx, created.ID)
	if err != nil {
		t.Fatalf("GetMessages failed: %v", err)
	}
	if len(gotMsgs) != 1 {
		t.Fatalf("expected 1 message, got %d", len(gotMsgs))
	}

	// Mutate returned slice element and append to it.
	gotMsgs[0].Content = "mutated by caller"
	gotMsgs = append(gotMsgs, types.Message{
		ID:       uuid.New(),
		ThreadID: created.ID,
		Role:     "assistant",
		Content:  "rogue append",
	})
	_ = gotMsgs

	// Stored messages must remain unaffected.
	persistedMsgs, err := mgr.GetMessages(ctx, created.ID)
	if err != nil {
		t.Fatalf("second GetMessages failed: %v", err)
	}
	if len(persistedMsgs) != 1 {
		t.Fatalf("expected stored message count to remain 1, got %d", len(persistedMsgs))
	}
	if persistedMsgs[0].Content != "first message" {
		t.Fatalf("expected stored content %q, got %q", "first message", persistedMsgs[0].Content)
	}
}