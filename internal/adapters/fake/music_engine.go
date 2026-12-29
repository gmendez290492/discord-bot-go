package fake

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/gmendez290492/discord-bot-go/internal/domain"
)

// MusicEngine simula Lavalink v4 + LavaSrc para pruebas unitarias y E2E multi-fuente.
type MusicEngine struct {
	mu           sync.RWMutex
	catalog      map[string][]domain.Track
	playing      map[string]*domain.Track
	paused       map[string]bool
	volumes      map[string]int
	resolveError error
}

// NewMusicEngine crea un motor de música simulado en memoria.
func NewMusicEngine() *MusicEngine {
	return &MusicEngine{
		catalog: make(map[string][]domain.Track),
		playing: make(map[string]*domain.Track),
		paused:  make(map[string]bool),
		volumes: make(map[string]int),
	}
}

// RegisterTracks registra pistas específicas que serán devueltas para una query/URL.
func (m *MusicEngine) RegisterTracks(query string, tracks ...domain.Track) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.catalog[query] = tracks
}

// SetResolveError fuerza un error al resolver pistas.
func (m *MusicEngine) SetResolveError(err error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.resolveError = err
}

func (m *MusicEngine) Resolve(_ context.Context, query, requestedBy string) ([]domain.Track, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if m.resolveError != nil {
		return nil, m.resolveError
	}
	if tracks, ok := m.catalog[query]; ok {
		out := make([]domain.Track, len(tracks))
		for i, tr := range tracks {
			tr.RequestedBy = requestedBy
			out[i] = tr
		}
		return out, nil
	}

	src := domain.DetectAudioSource(query)
	return []domain.Track{
		{
			ID:          fmt.Sprintf("%s-track-1", src),
			Encoded:     "encoded-" + string(src),
			Title:       "Track from " + string(src),
			Author:      "Demo Artist",
			URI:         query,
			Duration:    3 * time.Minute,
			Source:      src,
			RequestedBy: requestedBy,
		},
	}, nil
}

func (m *MusicEngine) Play(_ context.Context, guildID, _ string, track domain.Track) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	cp := track
	m.playing[guildID] = &cp
	m.paused[guildID] = false
	return nil
}

func (m *MusicEngine) Pause(_ context.Context, guildID string, paused bool) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.paused[guildID] = paused
	return nil
}

func (m *MusicEngine) Stop(_ context.Context, guildID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.playing, guildID)
	m.paused[guildID] = false
	return nil
}

func (m *MusicEngine) SetVolume(_ context.Context, guildID string, volume int) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.volumes[guildID] = volume
	return nil
}

// CurrentTrack devuelve la pista actualmente en reproducción en el simulador.
func (m *MusicEngine) CurrentTrack(guildID string) *domain.Track {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if tr, ok := m.playing[guildID]; ok && tr != nil {
		cp := *tr
		return &cp
	}
	return nil
}

// IsPaused indica si la reproducción en el servidor está pausada.
func (m *MusicEngine) IsPaused(guildID string) bool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.paused[guildID]
}

// Volume devuelve el volumen configurado en el simulador.
func (m *MusicEngine) Volume(guildID string) int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.volumes[guildID]
}
