package e2e_test

import (
	"context"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/gmendez290492/discord-bot-go/internal/adapters/fake"
	"github.com/gmendez290492/discord-bot-go/internal/adapters/storage"
	"github.com/gmendez290492/discord-bot-go/internal/application/eventbus"
	"github.com/gmendez290492/discord-bot-go/internal/application/music"
	"github.com/gmendez290492/discord-bot-go/internal/domain"
)

func TestMusicPlayerMultiSourceFlow_E2E(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	bus := eventbus.New(logger)
	engine := fake.NewMusicEngine()
	repo := storage.NewMemoryQueueRepo()
	svc := music.NewService(engine, repo, bus, logger)

	var requestedSources []domain.AudioSource
	bus.Subscribe(domain.EventTrackRequested, func(_ context.Context, ev domain.Event) error {
		p := ev.Payload.(domain.TrackRequestedPayload)
		requestedSources = append(requestedSources, p.Source)
		return nil
	})

	// Simular playlist de Spotify con 2 canciones resueltas por LavaSrc.
	engine.RegisterTracks("https://open.spotify.com/playlist/rock",
		domain.Track{ID: "sp-1", Title: "Spotify Track 1", Source: domain.SourceSpotify, Duration: 3 * time.Minute},
		domain.Track{ID: "sp-2", Title: "Spotify Track 2", Source: domain.SourceSpotify, Duration: 4 * time.Minute},
	)

	// 1. Usuario pide canción de YouTube -> arranca reproducción.
	if _, err := svc.Enqueue(ctx, music.EnqueueInput{
		GuildID:        "guild-music",
		VoiceChannelID: "sala-musica",
		RequestedBy:    "dj-1",
		Query:          "https://www.youtube.com/watch?v=yt123",
	}); err != nil {
		t.Fatalf("enqueue youtube: %v", err)
	}

	// 2. Otro usuario agrega playlist de Spotify y pista de Tidal.
	if _, err := svc.Enqueue(ctx, music.EnqueueInput{
		GuildID:        "guild-music",
		VoiceChannelID: "sala-musica",
		RequestedBy:    "dj-2",
		Query:          "https://open.spotify.com/playlist/rock",
	}); err != nil {
		t.Fatalf("enqueue spotify playlist: %v", err)
	}
	if _, err := svc.Enqueue(ctx, music.EnqueueInput{
		GuildID:        "guild-music",
		VoiceChannelID: "sala-musica",
		RequestedBy:    "dj-3",
		Query:          "https://tidal.com/browse/track/999",
	}); err != nil {
		t.Fatalf("enqueue tidal: %v", err)
	}

	q, err := svc.GetQueue(ctx, "guild-music")
	if err != nil {
		t.Fatalf("get queue: %v", err)
	}
	if q.Current == nil || q.Current.Source != domain.SourceYouTube || len(q.Upcoming) != 3 {
		t.Fatalf("expected youtube current + 3 upcoming tracks, got current=%+v upcoming=%d", q.Current, len(q.Upcoming))
	}

	// 3. Pausa, reanuda, cambia volumen y avanza automáticamente al terminar cada pista.
	if err := svc.Pause(ctx, "guild-music"); err != nil {
		t.Fatalf("pause: %v", err)
	}
	if err := svc.Resume(ctx, "guild-music"); err != nil {
		t.Fatalf("resume: %v", err)
	}
	if err := svc.SetVolume(ctx, "guild-music", 60); err != nil {
		t.Fatalf("volume: %v", err)
	}

	next, err := svc.OnTrackEnded(ctx, "guild-music")
	if err != nil || next == nil || next.ID != "sp-1" {
		t.Fatalf("expected sp-1 next, got %+v, err=%v", next, err)
	}

	if err := svc.Stop(ctx, "guild-music"); err != nil {
		t.Fatalf("stop: %v", err)
	}
	if engine.CurrentTrack("guild-music") != nil {
		t.Fatal("expected engine stopped after Stop()")
	}
	if len(requestedSources) != 3 {
		t.Fatalf("expected 3 EventTrackRequested events published, got %d", len(requestedSources))
	}
}
