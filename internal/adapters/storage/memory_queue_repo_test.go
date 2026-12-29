package storage_test

import (
	"context"
	"errors"
	"testing"

	"github.com/gmendez290492/discord-bot-go/internal/adapters/storage"
	"github.com/gmendez290492/discord-bot-go/internal/domain"
)

func TestMemoryQueueRepo_CRUD(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	repo := storage.NewMemoryQueueRepo()

	if err := repo.Save(ctx, nil); !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput, got %v", err)
	}
	if _, err := repo.Get(ctx, "g1"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
	if err := repo.Delete(ctx, "g1"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("expected ErrNotFound on delete, got %v", err)
	}

	q, _ := domain.NewGuildQueue("g1", "vc-1")
	if err := repo.Save(ctx, q); err != nil {
		t.Fatalf("save failed: %v", err)
	}
	got, err := repo.Get(ctx, "g1")
	if err != nil || got.VoiceChannelID != "vc-1" {
		t.Fatalf("get failed: %+v, err=%v", got, err)
	}
	if err := repo.Delete(ctx, "g1"); err != nil {
		t.Fatalf("delete failed: %v", err)
	}
}
