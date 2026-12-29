package ports

import (
	"context"

	"github.com/gmendez290492/discord-bot-go/internal/domain"
)

// TrackResolver resuelve URLs o búsquedas de texto (YouTube, Spotify, Tidal, etc.) en pistas reproducibles.
type TrackResolver interface {
	Resolve(ctx context.Context, query, requestedBy string) ([]domain.Track, error)
}

// AudioStreamer controla la reproducción real en el motor de audio (p. ej. Lavalink v4).
type AudioStreamer interface {
	Play(ctx context.Context, guildID, voiceChannelID string, track domain.Track) error
	Pause(ctx context.Context, guildID string, paused bool) error
	Stop(ctx context.Context, guildID string) error
	SetVolume(ctx context.Context, guildID string, volume int) error
}

// MusicEngine combina resolución de pistas y streaming bajo un puerto plug-in intercambiable.
type MusicEngine interface {
	TrackResolver
	AudioStreamer
}

// QueueRepository persiste la cola de reproducción por servidor.
type QueueRepository interface {
	Get(ctx context.Context, guildID string) (*domain.GuildQueue, error)
	Save(ctx context.Context, queue *domain.GuildQueue) error
	Delete(ctx context.Context, guildID string) error
}
