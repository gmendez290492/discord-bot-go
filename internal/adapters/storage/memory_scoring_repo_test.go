package storage_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/gmendez290492/discord-bot-go/internal/adapters/storage"
	"github.com/gmendez290492/discord-bot-go/internal/domain"
)

func TestMemoryScoringRepo_ScoresLeaderboardAndAudit(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	repo := storage.NewMemoryScoringRepo()

	if _, err := repo.GetOrCreate(ctx, "", "u1"); !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput, got %v", err)
	}
	if err := repo.Save(ctx, nil); !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput, got %v", err)
	}

	u1, _ := repo.GetOrCreate(ctx, "g1", "u1")
	u1.Balance = 150
	_ = repo.Save(ctx, u1)

	u2, _ := repo.GetOrCreate(ctx, "g1", "u2")
	u2.Balance = 250
	_ = repo.Save(ctx, u2)

	top, err := repo.TopByGuild(ctx, "g1", 1)
	if err != nil || len(top) != 1 || top[0].UserID != "u2" {
		t.Fatalf("expected u2 as top user, got %+v, err=%v", top, err)
	}

	if err := repo.RecordUpload(ctx, domain.UploadedSound{
		SoundID: "s1", GuildID: "g1", UploadedBy: "u2", Name: "Airhorn", UploadedAt: time.Now(),
	}); err != nil {
		t.Fatalf("record upload failed: %v", err)
	}
	list, err := repo.ListByGuild(ctx, "g1")
	if err != nil || len(list) != 1 || list[0].SoundID != "s1" {
		t.Fatalf("expected 1 audit record, got %+v, err=%v", list, err)
	}
}
