package scoring_test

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

func setupScoring(t *testing.T, rules domain.ScoringRules) (*scoring.Service, *fake.DiscordSoundboard, *storage.MemoryScoringRepo, *eventbus.InMemoryBus) {
	t.Helper()
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	bus := eventbus.New(logger)
	repo := storage.NewMemoryScoringRepo()
	sb := fake.NewDiscordSoundboard(8)
	svc := scoring.NewService(repo, sb, repo, bus, rules, logger)
	svc.RegisterEventHandlers(bus)
	return svc, sb, repo, bus
}

func TestScoringService_EventsCooldownAndAntiSelfReaction(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	rules := domain.ScoringRules{
		MessagePoints:   10,
		MessageCooldown: 60 * time.Second,
		ReactionPoints:  5,
		AudioUploadCost: 20,
		DailyCap:        100,
	}
	svc, _, _, bus := setupScoring(t, rules)

	now := time.Date(2026, 12, 28, 15, 0, 0, 0, time.UTC)
	svc.SetClock(func() time.Time { return now })

	// Primer mensaje suma 10 puntos.
	_ = bus.Publish(ctx, domain.Event{
		Type:    domain.EventMessageCreated,
		GuildID: "g1",
		Payload: domain.MessageCreatedPayload{GuildID: "g1", AuthorID: "u1"},
	})
	// Segundo mensaje 10s después ignorado por cooldown.
	now = now.Add(10 * time.Second)
	_ = bus.Publish(ctx, domain.Event{
		Type:    domain.EventMessageCreated,
		GuildID: "g1",
		Payload: domain.MessageCreatedPayload{GuildID: "g1", AuthorID: "u1"},
	})
	// Mensaje de un bot ignorado.
	_ = bus.Publish(ctx, domain.Event{
		Type:    domain.EventMessageCreated,
		GuildID: "g1",
		Payload: domain.MessageCreatedPayload{GuildID: "g1", AuthorID: "bot-1", IsBot: true},
	})
	// Auto-reacción ignorada.
	_ = bus.Publish(ctx, domain.Event{
		Type:    domain.EventReactionAdded,
		GuildID: "g1",
		Payload: domain.ReactionAddedPayload{GuildID: "g1", ReactorUserID: "u1", MessageAuthorID: "u1"},
	})
	// Reacción de otro usuario suma 5 puntos.
	_ = bus.Publish(ctx, domain.Event{
		Type:    domain.EventReactionAdded,
		GuildID: "g1",
		Payload: domain.ReactionAddedPayload{GuildID: "g1", ReactorUserID: "u2", MessageAuthorID: "u1"},
	})
	// Mensaje tras pasar el cooldown suma otros 10 puntos (total: 25).
	now = now.Add(60 * time.Second)
	_ = bus.Publish(ctx, domain.Event{
		Type:    domain.EventMessageCreated,
		GuildID: "g1",
		Payload: domain.MessageCreatedPayload{GuildID: "g1", AuthorID: "u1"},
	})

	bal, err := svc.GetBalance(ctx, "g1", "u1")
	if err != nil || bal.Balance != 25 {
		t.Fatalf("expected balance 25, got %+v, err=%v", bal, err)
	}
}

func TestScoringService_UploadCustomSoundAndAtomicRollback(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	rules := domain.ScoringRules{
		MessagePoints:   50,
		MessageCooldown: time.Second,
		ReactionPoints:  10,
		AudioUploadCost: 40,
		DailyCap:        200,
	}
	svc, sb, repo, bus := setupScoring(t, rules)

	req := domain.CustomSoundRequest{
		GuildID: "g1", UserID: "u1", Name: "EpicWin",
		Format: domain.AudioFormatMP3, EmojiName: "🔥",
		Volume: 0.85, Duration: 3 * time.Second, Data: []byte("mp3-bytes"),
	}

	// Sin puntos suficientes -> ErrInsufficientPoints.
	if _, err := svc.UploadCustomSound(ctx, req); !errors.Is(err, domain.ErrInsufficientPoints) {
		t.Fatalf("expected ErrInsufficientPoints, got %v", err)
	}

	// Acumular 50 puntos vía evento.
	_ = bus.Publish(ctx, domain.Event{
		Type:    domain.EventMessageCreated,
		GuildID: "g1",
		Payload: domain.MessageCreatedPayload{GuildID: "g1", AuthorID: "u1"},
	})

	// Simular error de Discord -> debe reembolsar automáticamente los 40 puntos.
	discordErr := errors.New("discord 503 unavailable")
	sb.FailNextUpload(discordErr)
	if _, err := svc.UploadCustomSound(ctx, req); !errors.Is(err, discordErr) {
		t.Fatalf("expected discordErr, got %v", err)
	}
	balAfterFail, _ := svc.GetBalance(ctx, "g1", "u1")
	if balAfterFail.Balance != 50 {
		t.Fatalf("expected full rollback to 50 points, got %d", balAfterFail.Balance)
	}

	// Reintento exitoso -> cobra 40 puntos, quedan 10 y registra auditoría.
	uploaded, err := svc.UploadCustomSound(ctx, req)
	if err != nil || uploaded.SoundID == "" || uploaded.PointsSpent != 40 {
		t.Fatalf("expected successful upload, got %+v, err=%v", uploaded, err)
	}
	balAfterOK, _ := svc.GetBalance(ctx, "g1", "u1")
	if balAfterOK.Balance != 10 || balAfterOK.SoundsUploaded != 1 {
		t.Fatalf("expected balance 10 and 1 upload, got %+v", balAfterOK)
	}

	audits, _ := repo.ListByGuild(ctx, "g1")
	if len(audits) != 1 || audits[0].Name != "EpicWin" {
		t.Fatalf("expected 1 audit entry, got %+v", audits)
	}
}
