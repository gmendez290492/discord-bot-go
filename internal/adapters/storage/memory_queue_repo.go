package storage

import (
	"context"
	"sync"

	"github.com/gmendez290492/discord-bot-go/internal/domain"
)

// MemoryQueueRepo implementa ports.QueueRepository en memoria de forma segura para concurrencia.
type MemoryQueueRepo struct {
	mu     sync.RWMutex
	queues map[string]*domain.GuildQueue
}

// NewMemoryQueueRepo crea un repositorio en memoria para colas de música.
func NewMemoryQueueRepo() *MemoryQueueRepo {
	return &MemoryQueueRepo{
		queues: make(map[string]*domain.GuildQueue),
	}
}

func (r *MemoryQueueRepo) Get(_ context.Context, guildID string) (*domain.GuildQueue, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	q, ok := r.queues[guildID]
	if !ok {
		return nil, domain.ErrNotFound
	}
	return q.Clone(), nil
}

func (r *MemoryQueueRepo) Save(_ context.Context, queue *domain.GuildQueue) error {
	if queue == nil || queue.GuildID == "" {
		return domain.ErrInvalidInput
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.queues[queue.GuildID] = queue.Clone()
	return nil
}

func (r *MemoryQueueRepo) Delete(_ context.Context, guildID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.queues[guildID]; !ok {
		return domain.ErrNotFound
	}
	delete(r.queues, guildID)
	return nil
}
