package fake

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/gmendez290492/discord-bot-go/internal/domain"
)

// DiscordSoundboard simula la API de Soundboard de Discord con límite de slots e inyección de errores.
type DiscordSoundboard struct {
	mu       sync.RWMutex
	maxSlots int
	sounds   map[string][]domain.UploadedSound
	nextErr  error
	seq      int
}

// NewDiscordSoundboard crea un simulador de Soundboard con un número máximo de slots por servidor.
func NewDiscordSoundboard(maxSlots int) *DiscordSoundboard {
	if maxSlots <= 0 {
		maxSlots = 8
	}
	return &DiscordSoundboard{
		maxSlots: maxSlots,
		sounds:   make(map[string][]domain.UploadedSound),
	}
}

// FailNextUpload configura un error transitorio que se devolverá en la próxima subida.
func (s *DiscordSoundboard) FailNextUpload(err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.nextErr = err
}

func (s *DiscordSoundboard) UploadSound(_ context.Context, req domain.CustomSoundRequest) (domain.UploadedSound, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.nextErr != nil {
		err := s.nextErr
		s.nextErr = nil
		return domain.UploadedSound{}, err
	}
	if len(s.sounds[req.GuildID]) >= s.maxSlots {
		return domain.UploadedSound{}, fmt.Errorf("guild soundboard slot limit (%d) reached", s.maxSlots)
	}

	s.seq++
	uploaded := domain.UploadedSound{
		SoundID:    fmt.Sprintf("snd-%d", s.seq),
		GuildID:    req.GuildID,
		UploadedBy: req.UserID,
		Name:       req.Name,
		EmojiName:  req.EmojiName,
		UploadedAt: time.Now(),
	}
	s.sounds[req.GuildID] = append(s.sounds[req.GuildID], uploaded)
	return uploaded, nil
}

// Sounds devuelve los audios actualmente subidos en un servidor.
func (s *DiscordSoundboard) Sounds(guildID string) []domain.UploadedSound {
	s.mu.RLock()
	defer s.mu.RUnlock()
	src := s.sounds[guildID]
	out := make([]domain.UploadedSound, len(src))
	copy(out, src)
	return out
}
