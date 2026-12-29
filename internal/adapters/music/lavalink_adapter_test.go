package music_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	musicadapter "github.com/gmendez290492/discord-bot-go/internal/adapters/music"
	"github.com/gmendez290492/discord-bot-go/internal/domain"
)

func TestLavalinkAdapter_ResolveAllLoadTypes(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "secret-pass" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		id := r.URL.Query().Get("identifier")
		w.Header().Set("Content-Type", "application/json")

		switch {
		case strings.Contains(id, "youtube.com"):
			_, _ = w.Write([]byte(`{"loadType":"track","data":{"encoded":"enc-yt","info":{"identifier":"yt1","title":"YT Song","author":"YT Author","uri":"https://youtube.com/watch?v=1","length":180000,"sourceName":"youtube"}}}`))
		case strings.Contains(id, "spotify.com"):
			_, _ = w.Write([]byte(`{"loadType":"playlist","data":{"tracks":[{"encoded":"enc-sp1","info":{"identifier":"sp1","title":"SP 1","author":"Artist","uri":"https://open.spotify.com/track/1","length":200000,"sourceName":"spotify"},"pluginInfo":{"artworkUrl":"https://img/1.jpg"}},{"encoded":"enc-sp2","info":{"identifier":"sp2","title":"SP 2","author":"Artist","uri":"https://open.spotify.com/track/2","length":210000,"sourceName":"spotify"}}]}}`))
		case strings.HasPrefix(id, "ytmsearch:"):
			_, _ = w.Write([]byte(`{"loadType":"search","data":[{"encoded":"enc-s1","info":{"identifier":"s1","title":"Found","author":"Band","uri":"https://youtube.com/watch?v=2","length":120000,"sourceName":"youtube"}}]}`))
		case strings.Contains(id, "empty"):
			_, _ = w.Write([]byte(`{"loadType":"empty","data":{}}`))
		default:
			_, _ = w.Write([]byte(`{"loadType":"error","data":{"message":"failed to load"}}`))
		}
	}))
	defer srv.Close()

	adapter := musicadapter.NewLavalinkAdapter(srv.URL, "secret-pass", "sess-1", srv.Client())
	ctx := context.Background()

	tracks, err := adapter.Resolve(ctx, "https://youtube.com/watch?v=1", "u1")
	if err != nil || len(tracks) != 1 || tracks[0].Source != domain.SourceYouTube {
		t.Fatalf("expected 1 youtube track, got %+v, err=%v", tracks, err)
	}

	plTracks, err := adapter.Resolve(ctx, "https://open.spotify.com/playlist/1", "u1")
	if err != nil || len(plTracks) != 2 || plTracks[0].ArtworkURL != "https://img/1.jpg" {
		t.Fatalf("expected 2 spotify tracks with artwork, got %+v, err=%v", plTracks, err)
	}

	searchTracks, err := adapter.Resolve(ctx, "rock clasico", "u1")
	if err != nil || len(searchTracks) != 1 || searchTracks[0].Title != "Found" {
		t.Fatalf("expected search result, got %+v, err=%v", searchTracks, err)
	}

	if _, err := adapter.Resolve(ctx, "https://tidal.com/empty", "u1"); !errors.Is(err, domain.ErrSourceUnavailable) {
		t.Fatalf("expected ErrSourceUnavailable on empty, got %v", err)
	}
	if _, err := adapter.Resolve(ctx, "https://tidal.com/broken", "u1"); !errors.Is(err, domain.ErrSourceUnavailable) {
		t.Fatalf("expected ErrSourceUnavailable on error, got %v", err)
	}
}

func TestLavalinkAdapter_PlayerControls(t *testing.T) {
	t.Parallel()

	var payloads []map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPatch {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		payloads = append(payloads, body)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	adapter := musicadapter.NewLavalinkAdapter(srv.URL, "secret-pass", "sess-99", srv.Client())
	ctx := context.Background()

	if err := adapter.Play(ctx, "g1", "vc1", domain.Track{Encoded: "enc-1"}); err != nil {
		t.Fatalf("play failed: %v", err)
	}
	if err := adapter.Pause(ctx, "g1", true); err != nil {
		t.Fatalf("pause failed: %v", err)
	}
	if err := adapter.SetVolume(ctx, "g1", 65); err != nil {
		t.Fatalf("set volume failed: %v", err)
	}
	if err := adapter.Stop(ctx, "g1"); err != nil {
		t.Fatalf("stop failed: %v", err)
	}

	if len(payloads) != 4 {
		t.Fatalf("expected 4 PATCH calls to lavalink, got %d", len(payloads))
	}

	noSess := musicadapter.NewLavalinkAdapter(srv.URL, "secret-pass", "", srv.Client())
	if err := noSess.Stop(ctx, "g1"); !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput without sessionID, got %v", err)
	}
}
