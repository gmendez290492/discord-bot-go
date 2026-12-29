package storage

import (
	"context"
	"sort"
	"sync"

	"github.com/gmendez290492/discord-bot-go/internal/domain"
)

// MemoryScoringRepo implementa ports.ScoreRepository y ports.SoundAuditRepository en memoria.
type MemoryScoringRepo struct {
	mu     sync.RWMutex
	scores map[string]*domain.UserScore
	audits map[string][]domain.UploadedSound
}

// NewMemoryScoringRepo crea un repositorio en memoria para puntuación y auditoría de audios.
func NewMemoryScoringRepo() *MemoryScoringRepo {
	return &MemoryScoringRepo{
		scores: make(map[string]*domain.UserScore),
		audits: make(map[string][]domain.UploadedSound),
	}
}

func scoreKey(guildID, userID string) string {
	return guildID + ":" + userID
}

func (r *MemoryScoringRepo) GetOrCreate(_ context.Context, guildID, userID string) (*domain.UserScore, error) {
	if guildID == "" || userID == "" {
		return nil, domain.ErrInvalidInput
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	key := scoreKey(guildID, userID)
	if existing, ok := r.scores[key]; ok {
		return existing.Clone(), nil
	}
	created := &domain.UserScore{
		GuildID: guildID,
		UserID:  userID,
	}
	r.scores[key] = created
	return created.Clone(), nil
}

func (r *MemoryScoringRepo) Save(_ context.Context, score *domain.UserScore) error {
	if score == nil || score.GuildID == "" || score.UserID == "" {
		return domain.ErrInvalidInput
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.scores[scoreKey(score.GuildID, score.UserID)] = score.Clone()
	return nil
}

func (r *MemoryScoringRepo) TopByGuild(_ context.Context, guildID string, limit int) ([]*domain.UserScore, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var list []*domain.UserScore
	for _, s := range r.scores {
		if s.GuildID == guildID {
			list = append(list, s.Clone())
		}
	}
	sort.Slice(list, func(i, j int) bool {
		if list[i].Balance != list[j].Balance {
			return list[i].Balance > list[j].Balance
		}
		if list[i].TotalEarned != list[j].TotalEarned {
			return list[i].TotalEarned > list[j].TotalEarned
		}
		return list[i].UserID < list[j].UserID
	})
	if limit > 0 && len(list) > limit {
		list = list[:limit]
	}
	return list, nil
}

func (r *MemoryScoringRepo) RecordUpload(_ context.Context, sound domain.UploadedSound) error {
	if sound.GuildID == "" || sound.SoundID == "" {
		return domain.ErrInvalidInput
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.audits[sound.GuildID] = append(r.audits[sound.GuildID], sound)
	return nil
}

func (r *MemoryScoringRepo) ListByGuild(_ context.Context, guildID string) ([]domain.UploadedSound, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	src := r.audits[guildID]
	out := make([]domain.UploadedSound, len(src))
	copy(out, src)
	return out, nil
}
