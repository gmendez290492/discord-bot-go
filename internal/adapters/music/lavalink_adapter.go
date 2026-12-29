package music

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/gmendez290492/discord-bot-go/internal/domain"
)

// LavalinkAdapter implementa ports.MusicEngine contra la API REST v4 de Lavalink + LavaSrc.
type LavalinkAdapter struct {
	baseURL    string
	password   string
	sessionID  string
	httpClient *http.Client
}

// NewLavalinkAdapter crea un cliente para un nodo Lavalink v4.
func NewLavalinkAdapter(baseURL, password, sessionID string, httpClient *http.Client) *LavalinkAdapter {
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 10 * time.Second}
	}
	return &LavalinkAdapter{
		baseURL:    strings.TrimRight(baseURL, "/"),
		password:   password,
		sessionID:  sessionID,
		httpClient: httpClient,
	}
}

type lavalinkTrack struct {
	Encoded string `json:"encoded"`
	Info    struct {
		Identifier string `json:"identifier"`
		Title      string `json:"title"`
		Author     string `json:"author"`
		URI        string `json:"uri"`
		ArtworkURL string `json:"artworkUrl"`
		Length     int64  `json:"length"`
		IsStream   bool   `json:"isStream"`
		SourceName string `json:"sourceName"`
	} `json:"info"`
	PluginInfo struct {
		ArtworkURL string `json:"artworkUrl"`
	} `json:"pluginInfo"`
}

type loadTracksResponse struct {
	LoadType string          `json:"loadType"`
	Data     json.RawMessage `json:"data"`
}

type playlistData struct {
	Tracks []lavalinkTrack `json:"tracks"`
}

type loadErrorData struct {
	Message string `json:"message"`
}

// Resolve consulta /v4/loadtracks soportando YouTube, Spotify, Tidal, Deezer y búsquedas de texto.
func (a *LavalinkAdapter) Resolve(ctx context.Context, query, requestedBy string) ([]domain.Track, error) {
	identifier := normalizeIdentifier(query)
	endpoint := fmt.Sprintf("%s/v4/loadtracks?identifier=%s", a.baseURL, url.QueryEscape(identifier))

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("build loadtracks request: %w", err)
	}
	req.Header.Set("Authorization", a.password)

	resp, err := a.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("lavalink loadtracks request: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		return nil, fmt.Errorf("lavalink loadtracks status %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}

	var parsed loadTracksResponse
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		return nil, fmt.Errorf("decode loadtracks response: %w", err)
	}

	switch parsed.LoadType {
	case "track":
		var tr lavalinkTrack
		if err := json.Unmarshal(parsed.Data, &tr); err != nil {
			return nil, fmt.Errorf("decode track data: %w", err)
		}
		return []domain.Track{mapLavalinkTrack(tr, requestedBy)}, nil
	case "playlist":
		var pl playlistData
		if err := json.Unmarshal(parsed.Data, &pl); err != nil {
			return nil, fmt.Errorf("decode playlist data: %w", err)
		}
		tracks := make([]domain.Track, 0, len(pl.Tracks))
		for _, tr := range pl.Tracks {
			tracks = append(tracks, mapLavalinkTrack(tr, requestedBy))
		}
		return tracks, nil
	case "search":
		var results []lavalinkTrack
		if err := json.Unmarshal(parsed.Data, &results); err != nil {
			return nil, fmt.Errorf("decode search data: %w", err)
		}
		if len(results) == 0 {
			return nil, domain.ErrSourceUnavailable
		}
		return []domain.Track{mapLavalinkTrack(results[0], requestedBy)}, nil
	case "empty":
		return nil, domain.ErrSourceUnavailable
	case "error":
		var errData loadErrorData
		_ = json.Unmarshal(parsed.Data, &errData)
		return nil, fmt.Errorf("lavalink load error (%s): %w", errData.Message, domain.ErrSourceUnavailable)
	default:
		return nil, fmt.Errorf("unknown lavalink loadType %q: %w", parsed.LoadType, domain.ErrSourceUnavailable)
	}
}

func (a *LavalinkAdapter) Play(ctx context.Context, guildID, _ string, track domain.Track) error {
	payload := map[string]any{
		"track": map[string]any{
			"encoded": track.Encoded,
		},
	}
	return a.patchPlayer(ctx, guildID, payload)
}

func (a *LavalinkAdapter) Pause(ctx context.Context, guildID string, paused bool) error {
	return a.patchPlayer(ctx, guildID, map[string]any{"paused": paused})
}

func (a *LavalinkAdapter) Stop(ctx context.Context, guildID string) error {
	return a.patchPlayer(ctx, guildID, map[string]any{
		"track": map[string]any{"encoded": nil},
	})
}

func (a *LavalinkAdapter) SetVolume(ctx context.Context, guildID string, volume int) error {
	return a.patchPlayer(ctx, guildID, map[string]any{"volume": volume})
}

func (a *LavalinkAdapter) patchPlayer(ctx context.Context, guildID string, body map[string]any) error {
	if a.sessionID == "" {
		return fmt.Errorf("lavalink session ID not initialized: %w", domain.ErrInvalidInput)
	}
	raw, err := json.Marshal(body)
	if err != nil {
		return fmt.Errorf("marshal lavalink player payload: %w", err)
	}

	endpoint := fmt.Sprintf("%s/v4/sessions/%s/players/%s", a.baseURL, url.PathEscape(a.sessionID), url.PathEscape(guildID))
	req, err := http.NewRequestWithContext(ctx, http.MethodPatch, endpoint, bytes.NewReader(raw))
	if err != nil {
		return fmt.Errorf("build patch player request: %w", err)
	}
	req.Header.Set("Authorization", a.password)
	req.Header.Set("Content-Type", "application/json")

	resp, err := a.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("lavalink patch player: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		return fmt.Errorf("lavalink player update status %d: %s", resp.StatusCode, strings.TrimSpace(string(msg)))
	}
	return nil
}

func normalizeIdentifier(query string) string {
	q := strings.TrimSpace(query)
	if strings.HasPrefix(q, "http://") || strings.HasPrefix(q, "https://") || strings.HasPrefix(q, "spotify:") {
		return q
	}
	if strings.Contains(q, "search:") {
		return q
	}
	return "ytmsearch:" + q
}

func mapLavalinkTrack(tr lavalinkTrack, requestedBy string) domain.Track {
	artwork := tr.Info.ArtworkURL
	if artwork == "" {
		artwork = tr.PluginInfo.ArtworkURL
	}
	source := domain.AudioSource(strings.ToLower(tr.Info.SourceName))
	if source == "" {
		source = domain.DetectAudioSource(tr.Info.URI)
	}
	return domain.Track{
		ID:          tr.Info.Identifier,
		Encoded:     tr.Encoded,
		Title:       tr.Info.Title,
		Author:      tr.Info.Author,
		URI:         tr.Info.URI,
		ArtworkURL:  artwork,
		Duration:    time.Duration(tr.Info.Length) * time.Millisecond,
		Source:      source,
		RequestedBy: requestedBy,
		IsStream:    tr.Info.IsStream,
	}
}
