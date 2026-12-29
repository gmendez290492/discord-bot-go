package discord_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	discordadapter "github.com/gmendez290492/discord-bot-go/internal/adapters/discord"
	"github.com/gmendez290492/discord-bot-go/internal/domain"
)

func TestSoundboardAdapter_UploadSound(t *testing.T) {
	t.Parallel()

	var captured map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/guilds/guild-1/soundboard-sounds" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		if r.Header.Get("Authorization") != "Bot test-token" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		_ = json.NewDecoder(r.Body).Decode(&captured)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"sound_id":"998877","name":"Victoria","emoji_name":"🎉"}`))
	}))
	defer srv.Close()

	adapter := discordadapter.NewSoundboardAdapter(srv.URL, "test-token", srv.Client())
	uploaded, err := adapter.UploadSound(context.Background(), domain.CustomSoundRequest{
		GuildID:   "guild-1",
		UserID:    "user-1",
		Name:      "Victoria",
		Format:    domain.AudioFormatMP3,
		EmojiName: "🎉",
		Volume:    0.9,
		Duration:  2 * time.Second,
		Data:      []byte("fake-mp3-data"),
	})
	if err != nil {
		t.Fatalf("upload failed: %v", err)
	}
	if uploaded.SoundID != "998877" || uploaded.Name != "Victoria" {
		t.Fatalf("unexpected uploaded response: %+v", uploaded)
	}
	soundURI, _ := captured["sound"].(string)
	if !strings.HasPrefix(soundURI, "data:audio/mpeg;base64,") {
		t.Fatalf("expected data URI prefix for mp3, got %q", soundURI)
	}

	noToken := discordadapter.NewSoundboardAdapter(srv.URL, "", srv.Client())
	_, err = noToken.UploadSound(context.Background(), domain.CustomSoundRequest{
		GuildID: "guild-1", UserID: "user-1", Name: "Victoria",
		Format: domain.AudioFormatOGG, Volume: 1, Duration: time.Second, Data: []byte("ogg"),
	})
	if !errors.Is(err, domain.ErrUnauthorized) {
		t.Fatalf("expected ErrUnauthorized without token, got %v", err)
	}
}
