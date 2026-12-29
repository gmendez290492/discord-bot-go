package music_test

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"

	"github.com/gmendez290492/discord-bot-go/internal/adapters/fake"
	"github.com/gmendez290492/discord-bot-go/internal/adapters/storage"
	"github.com/gmendez290492/discord-bot-go/internal/application/eventbus"
	"github.com/gmendez290492/discord-bot-go/internal/application/music"
	"github.com/gmendez290492/discord-bot-go/internal/domain"
)

func setupMusic(t *testing.T) (*music.Service, *fake.MusicEngine, *eventbus.InMemoryBus) {
	t.Helper()
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	bus := eventbus.New(logger)
	engine := fake.NewMusicEngine()
	repo := storage.NewMemoryQueueRepo()
	svc := music.NewService(engine, repo, bus, logger)
	return svc, engine, bus
}

func TestMusicService_EnqueueSkipPauseStopAndVolume(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	svc, engine, _ := setupMusic(t)

	// Encolar pista de YouTube -> inicia reproducción inmediatamente.
	res1, err := svc.Enqueue(ctx, music.EnqueueInput{
		GuildID:        "g1",
		VoiceChannelID: "vc-music",
		RequestedBy:    "u1",
		Query:          "https://youtube.com/watch?v=abc",
	})
	if err != nil || !res1.StartedPlayback || res1.NowPlaying == nil {
		t.Fatalf("expected immediate playback, got %+v, err=%v", res1, err)
	}

	// Encolar pista de Tidal -> queda en cola sin interrumpir la actual.
	res2, err := svc.Enqueue(ctx, music.EnqueueInput{
		GuildID:        "g1",
		VoiceChannelID: "vc-music",
		RequestedBy:    "u2",
		Query:          "https://tidal.com/browse/track/555",
	})
	if err != nil || res2.StartedPlayback {
		t.Fatalf("expected queued track without restarting, got %+v, err=%v", res2, err)
	}

	if err := svc.Pause(ctx, "g1"); err != nil || !engine.IsPaused("g1") {
		t.Fatalf("pause failed: %v", err)
	}
	if err := svc.Resume(ctx, "g1"); err != nil || engine.IsPaused("g1") {
		t.Fatalf("resume failed: %v", err)
	}
	if err := svc.SetVolume(ctx, "g1", 70); err != nil || engine.Volume("g1") != 70 {
		t.Fatalf("volume failed: %v", err)
	}

	// Skip pasa a la pista de Tidal.
	next, err := svc.Skip(ctx, "g1")
	if err != nil || next == nil || next.Source != domain.SourceTidal {
		t.Fatalf("expected tidal track on skip, got %+v, err=%v", next, err)
	}

	// Al terminar última pista, se detiene y pasa a idle.
	afterLast, err := svc.OnTrackEnded(ctx, "g1")
	if err != nil || afterLast != nil {
		t.Fatalf("expected nil after last track, got %+v, err=%v", afterLast, err)
	}

	q, err := svc.GetQueue(ctx, "g1")
	if err != nil || q.State != domain.PlaybackIdle {
		t.Fatalf("expected idle queue, got %+v, err=%v", q, err)
	}

	if err := svc.Stop(ctx, "g1"); err != nil {
		t.Fatalf("stop failed: %v", err)
	}
}

func TestMusicService_ErrorHandling(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	svc, engine, _ := setupMusic(t)

	if _, err := svc.Enqueue(ctx, music.EnqueueInput{}); !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput, got %v", err)
	}

	engine.SetResolveError(domain.ErrSourceUnavailable)
	if _, err := svc.Enqueue(ctx, music.EnqueueInput{
		GuildID:        "g1",
		VoiceChannelID: "vc-1",
		RequestedBy:    "u1",
		Query:          "broken query",
	}); !errors.Is(err, domain.ErrSourceUnavailable) {
		t.Fatalf("expected ErrSourceUnavailable, got %v", err)
	}

	if err := svc.SetVolume(ctx, "g1", 150); !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput for invalid volume, got %v", err)
	}
	if err := svc.Stop(ctx, "unknown-guild"); err != nil {
		t.Fatalf("stopping unknown guild should be idempotent, got %v", err)
	}
}
