package ports

import (
	"context"

	"github.com/gmendez290492/discord-bot-go/internal/domain"
)

// EventHandler procesa un evento de dominio recibido desde el EventBus.
type EventHandler func(ctx context.Context, event domain.Event) error

// EventBus desacopla a los adaptadores de entrada (Discord Gateway) de los casos de uso.
type EventBus interface {
	Subscribe(eventType domain.EventType, handler EventHandler)
	Publish(ctx context.Context, event domain.Event) error
}
