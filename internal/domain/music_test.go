package domain_test

import (
	"errors"
	"testing"

	"github.com/gmendez290492/discord-bot-go/internal/domain"
)

func TestDetectAudioSource(t *testing.T) {
	t.Parallel()

	tests := []struct {
		query string
		want  domain.AudioSource
	}{
		{"https://www.youtube.com/watch?v=abc", domain.SourceYouTube},
		{"https://youtu.be/abc", domain.SourceYouTube},
		{"https://open.spotify.com/track/123", domain.SourceSpotify},
		{"spotify:playlist:xyz", domain.SourceSpotify},
		{"https://tidal.com/browse/track/999", domain.SourceTidal},
		{"https://music.apple.com/mx/album/1", domain.SourceAppleMusic},
		{"https://www.deezer.com/track/5", domain.SourceDeezer},
		{"https://soundcloud.com/artist/song", domain.SourceSoundCloud},
		{"https://example.com/audio.mp3", domain.SourceDirect},
		{"daft punk around the world", domain.SourceSearch},
	}

	for _, tc := range tests {
		if got := domain.DetectAudioSource(tc.query); got != tc.want {
			t.Errorf("DetectAudioSource(%q) = %s, want %s", tc.query, got, tc.want)
		}
	}
}

func TestGuildQueue_Operations(t *testing.T) {
	t.Parallel()

	if _, err := domain.NewGuildQueue("", "vc-1"); !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput, got %v", err)
	}

	q, err := domain.NewGuildQueue("g1", "vc-1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	q.Enqueue(domain.Track{ID: "1", Title: "Song 1"}, domain.Track{ID: "2", Title: "Song 2"})
	first, ok := q.PopNext()
	if !ok || first.ID != "1" || q.State != domain.PlaybackPlaying {
		t.Fatalf("expected Song 1 playing, got %+v, ok=%t", first, ok)
	}

	q.LoopTrack = true
	looped, ok := q.PopNext()
	if !ok || looped.ID != "1" {
		t.Fatalf("expected Song 1 looped, got %+v", looped)
	}

	q.LoopTrack = false
	second, ok := q.PopNext()
	if !ok || second.ID != "2" {
		t.Fatalf("expected Song 2, got %+v", second)
	}

	if _, ok := q.PopNext(); ok || q.State != domain.PlaybackIdle {
		t.Fatal("expected idle state after queue exhausted")
	}

	if err := q.SetVolume(120); !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput for volume > 100, got %v", err)
	}
	if err := q.SetVolume(50); err != nil || q.Volume != 50 {
		t.Fatalf("expected volume 50, got %d, err=%v", q.Volume, err)
	}

	clone := q.Clone()
	q.Clear()
	if clone.Volume != 50 {
		t.Fatal("clone mutated unexpectedly")
	}
	var nilQueue *domain.GuildQueue
	if nilQueue.Clone() != nil {
		t.Fatal("expected nil clone")
	}
}
