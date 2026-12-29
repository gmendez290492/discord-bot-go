package eventbus

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"

	"github.com/gmendez290492/discord-bot-go/internal/domain"
	"github.com/gmendez290492/discord-bot-go/internal/ports"
)

// InMemoryBus implementa ports.EventBus de forma segura para concurrencia,
// aislando errores y recuperando panics por cada suscriptor.
type InMemoryBus struct {
	mu       sync.RWMutex
	handlers map[domain.EventType][]ports.EventHandler
	logger   *slog.Logger
}

// New crea una nueva instancia de InMemoryBus.
func New(logger *slog.Logger) *InMemoryBus {
	if logger == nil {
		logger = slog.Default()
	}
	return &InMemoryBus{
		handlers: make(map[domain.EventType][]ports.EventHandler),
		logger:   logger,
	}
}

// Subscribe registra un handler para un tipo de evento específico.
func (b *InMemoryBus) Subscribe(eventType domain.EventType, handler ports.EventHandler) {
	if handler == nil {
		return
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	b.handlers[eventType] = append(b.handlers[eventType], handler)
}

// Publish despacha el evento a todos los handlers suscritos y agrega cualquier error ocurrido.
func (b *InMemoryBus) Publish(ctx context.Context, event domain.Event) error {
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("publish cancelled: %w", err)
	}

	b.mu.RLock()
	registered := b.handlers[event.Type]
	handlers := make([]ports.EventHandler, len(registered))
	copy(handlers, registered)
	b.mu.RUnlock()

	var errs []error
	for _, h := range handlers {
		if err := b.safeInvoke(ctx, h, event); err != nil {
			b.logger.Error("event handler failed",
				slog.String("event_type", string(event.Type)),
				slog.String("guild_id", event.GuildID),
				slog.Any("error", err),
			)
			errs = append(errs, err)
		}
	}

	return errors.Join(errs...)
}

func (b *InMemoryBus) safeInvoke(ctx context.Context, handler ports.EventHandler, event domain.Event) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("handler panic on event %s: %v", event.Type, r)
		}
	}()
	return handler(ctx, event)
}
