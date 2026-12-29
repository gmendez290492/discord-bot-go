package domain

import (
	"fmt"
	"strings"
	"time"
)

// AudioSource identifica el proveedor de origen de una pista o playlist.
type AudioSource string

const (
	SourceYouTube    AudioSource = "youtube"
	SourceSpotify    AudioSource = "spotify"
	SourceTidal      AudioSource = "tidal"
	SourceAppleMusic AudioSource = "applemusic"
	SourceDeezer     AudioSource = "deezer"
	SourceSoundCloud AudioSource = "soundcloud"
	SourceDirect     AudioSource = "direct"
	SourceSearch     AudioSource = "search"
)

// DetectAudioSource infiere el proveedor a partir de una URL o consulta de texto.
func DetectAudioSource(query string) AudioSource {
	q := strings.ToLower(strings.TrimSpace(query))
	switch {
	case strings.Contains(q, "youtube.com") || strings.Contains(q, "youtu.be"):
		return SourceYouTube
	case strings.Contains(q, "spotify.com") || strings.HasPrefix(q, "spotify:"):
		return SourceSpotify
	case strings.Contains(q, "tidal.com"):
		return SourceTidal
	case strings.Contains(q, "music.apple.com"):
		return SourceAppleMusic
	case strings.Contains(q, "deezer.com"):
		return SourceDeezer
	case strings.Contains(q, "soundcloud.com"):
		return SourceSoundCloud
	case strings.HasPrefix(q, "http://") || strings.HasPrefix(q, "https://"):
		return SourceDirect
	default:
		return SourceSearch
	}
}

// Track representa una pista de audio normalizada independiente de la fuente.
type Track struct {
	ID          string
	Encoded     string
	Title       string
	Author      string
	URI         string
	ArtworkURL  string
	Duration    time.Duration
	Source      AudioSource
	RequestedBy string
	IsStream    bool
}

// PlaybackState representa el estado actual del reproductor en un servidor.
type PlaybackState string

const (
	PlaybackIdle    PlaybackState = "idle"
	PlaybackPlaying PlaybackState = "playing"
	PlaybackPaused  PlaybackState = "paused"
)

// TrackRequestedPayload es el payload emitido en el EventBus cuando se solicita música.
type TrackRequestedPayload struct {
	GuildID        string
	VoiceChannelID string
	RequestedBy    string
	Query          string
	Source         AudioSource
	TracksAdded    int
}

// GuildQueue modela la cola y estado de reproducción de un servidor Discord.
type GuildQueue struct {
	GuildID        string
	VoiceChannelID string
	Current        *Track
	Upcoming       []Track
	State          PlaybackState
	Volume         int
	LoopTrack      bool
}

// NewGuildQueue crea una cola inicial con volumen por defecto en 80%.
func NewGuildQueue(guildID, voiceChannelID string) (*GuildQueue, error) {
	if guildID == "" {
		return nil, ErrInvalidInput
	}
	return &GuildQueue{
		GuildID:        guildID,
		VoiceChannelID: voiceChannelID,
		State:          PlaybackIdle,
		Volume:         80,
	}, nil
}

// Enqueue agrega una o más pistas al final de la cola.
func (q *GuildQueue) Enqueue(tracks ...Track) {
	q.Upcoming = append(q.Upcoming, tracks...)
}

// PopNext obtiene la siguiente pista a reproducir y la coloca como Current.
func (q *GuildQueue) PopNext() (*Track, bool) {
	if q.LoopTrack && q.Current != nil {
		cp := *q.Current
		q.Current = &cp
		q.State = PlaybackPlaying
		return &cp, true
	}
	if len(q.Upcoming) == 0 {
		q.Current = nil
		q.State = PlaybackIdle
		return nil, false
	}
	next := q.Upcoming[0]
	q.Upcoming = q.Upcoming[1:]
	q.Current = &next
	q.State = PlaybackPlaying
	return &next, true
}

// SetVolume actualiza el volumen dentro del rango válido [0, 100].
func (q *GuildQueue) SetVolume(vol int) error {
	if vol < 0 || vol > 100 {
		return fmt.Errorf("volume %d out of range [0,100]: %w", vol, ErrInvalidInput)
	}
	q.Volume = vol
	return nil
}

// Clear detiene y limpia completamente la cola.
func (q *GuildQueue) Clear() {
	q.Current = nil
	q.Upcoming = nil
	q.State = PlaybackIdle
	q.LoopTrack = false
}

// Clone devuelve una copia profunda de la cola.
func (q *GuildQueue) Clone() *GuildQueue {
	if q == nil {
		return nil
	}
	var currentCopy *Track
	if q.Current != nil {
		t := *q.Current
		currentCopy = &t
	}
	upcomingCopy := make([]Track, len(q.Upcoming))
	copy(upcomingCopy, q.Upcoming)

	return &GuildQueue{
		GuildID:        q.GuildID,
		VoiceChannelID: q.VoiceChannelID,
		Current:        currentCopy,
		Upcoming:       upcomingCopy,
		State:          q.State,
		Volume:         q.Volume,
		LoopTrack:      q.LoopTrack,
	}
}
