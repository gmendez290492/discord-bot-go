package storage_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/gmendez290492/discord-bot-go/internal/adapters/storage"
	"github.com/gmendez290492/discord-bot-go/internal/domain"
)

func TestMemoryLectureRepo_CRUD(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	repo := storage.NewMemoryLectureRepo()

	if err := repo.Save(ctx, nil); !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput on nil save, got %v", err)
	}
	if _, err := repo.GetByChannel(ctx, "g1", "c1"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
	if err := repo.Delete(ctx, "g1", "c1"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("expected ErrNotFound on delete, got %v", err)
	}

	s, _ := domain.NewLectureSession("g1", "c1", "host", nil, nil, time.Now())
	if err := repo.Save(ctx, s); err != nil {
		t.Fatalf("save failed: %v", err)
	}

	got, err := repo.GetByChannel(ctx, "g1", "c1")
	if err != nil || got.StartedBy != "host" {
		t.Fatalf("get failed: %v, err=%v", got, err)
	}

	list, err := repo.ListByGuild(ctx, "g1")
	if err != nil || len(list) != 1 {
		t.Fatalf("expected 1 session in guild, got %d, err=%v", len(list), err)
	}

	if err := repo.Delete(ctx, "g1", "c1"); err != nil {
		t.Fatalf("delete failed: %v", err)
	}
}
