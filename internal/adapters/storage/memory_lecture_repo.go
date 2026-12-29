package storage

import (
	"context"
	"sync"

	"github.com/gmendez290492/discord-bot-go/internal/domain"
)

// MemoryLectureRepo implementa ports.LectureRepository en memoria con seguridad de concurrencia.
type MemoryLectureRepo struct {
	mu       sync.RWMutex
	sessions map[string]*domain.LectureSession
}

// NewMemoryLectureRepo crea un repositorio en memoria para sesiones de ponencia.
func NewMemoryLectureRepo() *MemoryLectureRepo {
	return &MemoryLectureRepo{
		sessions: make(map[string]*domain.LectureSession),
	}
}

func lectureKey(guildID, channelID string) string {
	return guildID + ":" + channelID
}

func (r *MemoryLectureRepo) Save(_ context.Context, session *domain.LectureSession) error {
	if session == nil {
		return domain.ErrInvalidInput
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.sessions[lectureKey(session.GuildID, session.ChannelID)] = session.Clone()
	return nil
}

func (r *MemoryLectureRepo) GetByChannel(_ context.Context, guildID, channelID string) (*domain.LectureSession, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	s, ok := r.sessions[lectureKey(guildID, channelID)]
	if !ok {
		return nil, domain.ErrNotFound
	}
	return s.Clone(), nil
}

func (r *MemoryLectureRepo) Delete(_ context.Context, guildID, channelID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	key := lectureKey(guildID, channelID)
	if _, ok := r.sessions[key]; !ok {
		return domain.ErrNotFound
	}
	delete(r.sessions, key)
	return nil
}

func (r *MemoryLectureRepo) ListByGuild(_ context.Context, guildID string) ([]*domain.LectureSession, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var result []*domain.LectureSession
	for _, s := range r.sessions {
		if s.GuildID == guildID {
			result = append(result, s.Clone())
		}
	}
	return result, nil
}
