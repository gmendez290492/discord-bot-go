package e2e_test

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/gmendez290492/discord-bot-go/internal/adapters/fake"
	"github.com/gmendez290492/discord-bot-go/internal/adapters/storage"
	"github.com/gmendez290492/discord-bot-go/internal/application/eventbus"
	"github.com/gmendez290492/discord-bot-go/internal/application/scoring"
	"github.com/gmendez290492/discord-bot-go/internal/domain"
)

func TestScoringAndCustomAudioUploadFlow_E2E(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	bus := eventbus.New(logger)
	repo := storage.NewMemoryScoringRepo()
	soundboard := fake.NewDiscordSoundboard(8)

	rules := domain.ScoringRules{
		MessagePoints:   25,
		MessageCooldown: 30 * time.Second,
		ReactionPoints:  15,
		AudioUploadCost: 50,
		DailyCap:        200,
	}
	svc := scoring.NewService(repo, soundboard, repo, bus, rules, logger)
	svc.RegisterEventHandlers(bus)

	currentTime := time.Date(2026, 12, 28, 18, 0, 0, 0, time.UTC)
	svc.SetClock(func() time.Time { return currentTime })

	var uploadedEvents []domain.UploadedSound
	bus.Subscribe(domain.EventSoundUploaded, func(_ context.Context, ev domain.Event) error {
		p := ev.Payload.(domain.SoundUploadedPayload)
		uploadedEvents = append(uploadedEvents, p.Sound)
		return nil
	})

	// 1. Usuario interactúa: 2 mensajes separados por cooldown + 1 reacción recibida = 65 pts.
	_ = bus.Publish(ctx, domain.Event{
		Type:    domain.EventMessageCreated,
		GuildID: "guild-community",
		Payload: domain.MessageCreatedPayload{GuildID: "guild-community", AuthorID: "alice"},
	})
	currentTime = currentTime.Add(35 * time.Second)
	_ = bus.Publish(ctx, domain.Event{
		Type:    domain.EventMessageCreated,
		GuildID: "guild-community",
		Payload: domain.MessageCreatedPayload{GuildID: "guild-community", AuthorID: "alice"},
	})
	_ = bus.Publish(ctx, domain.Event{
		Type:    domain.EventReactionAdded,
		GuildID: "guild-community",
		Payload: domain.ReactionAddedPayload{GuildID: "guild-community", ReactorUserID: "bob", MessageAuthorID: "alice"},
	})

	top, err := svc.Leaderboard(ctx, "guild-community", 5)
	if err != nil || len(top) != 1 || top[0].UserID != "alice" || top[0].Balance != 65 {
		t.Fatalf("expected alice leading with 65 pts, got %+v, err=%v", top, err)
	}

	// 2. Intenta subir audio demasiado largo (>5.2s) -> rechazado sin gastar puntos.
	_, err = svc.UploadCustomSound(ctx, domain.CustomSoundRequest{
		GuildID: "guild-community", UserID: "alice", Name: "MuyLargo",
		Format: domain.AudioFormatMP3, Volume: 0.8, Duration: 8 * time.Second, Data: []byte("mp3"),
	})
	if !errors.Is(err, domain.ErrAudioValidation) {
		t.Fatalf("expected ErrAudioValidation, got %v", err)
	}

	// 3. Sube audio OGG válido -> cobra 50 pts, quedan 15 pts, persiste en Soundboard y emite evento.
	sound, err := svc.UploadCustomSound(ctx, domain.CustomSoundRequest{
		GuildID: "guild-community", UserID: "alice", Name: "Fanfarria",
		Format: domain.AudioFormatOGG, EmojiName: "🎺", Volume: 0.9, Duration: 3 * time.Second, Data: []byte("OggS-audio"),
	})
	if err != nil {
		t.Fatalf("expected upload success, got %v", err)
	}
	if sound.Name != "Fanfarria" || sound.PointsSpent != 50 {
		t.Fatalf("unexpected sound result: %+v", sound)
	}

	bal, _ := svc.GetBalance(ctx, "guild-community", "alice")
	if bal.Balance != 15 || bal.SoundsUploaded != 1 {
		t.Fatalf("expected remaining 15 pts and 1 sound uploaded, got %+v", bal)
	}
	if len(soundboard.Sounds("guild-community")) != 1 || len(uploadedEvents) != 1 {
		t.Fatalf("expected 1 sound in soundboard and 1 published event")
	}
}
