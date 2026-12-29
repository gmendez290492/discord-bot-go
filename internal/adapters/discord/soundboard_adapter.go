package discord

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/gmendez290492/discord-bot-go/internal/domain"
)

const defaultDiscordAPIBase = "https://discord.com/api/v10"

// SoundboardAdapter implementa ports.SoundboardUploader usando la REST API v10 de Discord.
type SoundboardAdapter struct {
	baseURL    string
	botToken   string
	httpClient *http.Client
}

// NewSoundboardAdapter crea un adaptador HTTP hacia POST /guilds/{guild.id}/soundboard-sounds.
func NewSoundboardAdapter(baseURL, botToken string, httpClient *http.Client) *SoundboardAdapter {
	if strings.TrimSpace(baseURL) == "" {
		baseURL = defaultDiscordAPIBase
	}
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 15 * time.Second}
	}
	return &SoundboardAdapter{
		baseURL:    strings.TrimRight(baseURL, "/"),
		botToken:   botToken,
		httpClient: httpClient,
	}
}

type createSoundboardPayload struct {
	Name      string  `json:"name"`
	Sound     string  `json:"sound"`
	Volume    float64 `json:"volume"`
	EmojiName string  `json:"emoji_name,omitempty"`
}

type createSoundboardResponse struct {
	SoundID   string `json:"sound_id"`
	Name      string `json:"name"`
	EmojiName string `json:"emoji_name"`
}

// UploadSound codifica el archivo en Data URI Base64 y lo sube al Soundboard del servidor.
func (a *SoundboardAdapter) UploadSound(ctx context.Context, req domain.CustomSoundRequest) (domain.UploadedSound, error) {
	if err := req.Validate(); err != nil {
		return domain.UploadedSound{}, err
	}
	if strings.TrimSpace(a.botToken) == "" {
		return domain.UploadedSound{}, fmt.Errorf("discord bot token is required: %w", domain.ErrUnauthorized)
	}

	mimeType, err := req.Format.MIMEType()
	if err != nil {
		return domain.UploadedSound{}, err
	}

	dataURI := fmt.Sprintf("data:%s;base64,%s", mimeType, base64.StdEncoding.EncodeToString(req.Data))
	volume := req.Volume
	if volume == 0 {
		volume = 1.0
	}

	payload := createSoundboardPayload{
		Name:      strings.TrimSpace(req.Name),
		Sound:     dataURI,
		Volume:    volume,
		EmojiName: req.EmojiName,
	}
	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		return domain.UploadedSound{}, fmt.Errorf("marshal soundboard payload: %w", err)
	}

	endpoint := fmt.Sprintf("%s/guilds/%s/soundboard-sounds", a.baseURL, url.PathEscape(req.GuildID))
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(bodyBytes))
	if err != nil {
		return domain.UploadedSound{}, fmt.Errorf("build soundboard request: %w", err)
	}
	httpReq.Header.Set("Authorization", "Bot "+a.botToken)
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := a.httpClient.Do(httpReq)
	if err != nil {
		return domain.UploadedSound{}, fmt.Errorf("discord soundboard post: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		return domain.UploadedSound{}, fmt.Errorf("discord soundboard status %d: %s", resp.StatusCode, strings.TrimSpace(string(msg)))
	}

	var parsed createSoundboardResponse
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		return domain.UploadedSound{}, fmt.Errorf("decode soundboard response: %w", err)
	}

	return domain.UploadedSound{
		SoundID:    parsed.SoundID,
		GuildID:    req.GuildID,
		UploadedBy: req.UserID,
		Name:       parsed.Name,
		EmojiName:  parsed.EmojiName,
		UploadedAt: time.Now(),
	}, nil
}
