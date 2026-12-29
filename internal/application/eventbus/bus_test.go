package eventbus_test

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gmendez290492/discord-bot-go/internal/application/eventbus"
	"github.com/gmendez290492/discord-bot-go/internal/domain"
)

func discardLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func TestInMemoryBus_PublishAndSubscribe(t *testing.T) {
	t.Parallel()

	bus := eventbus.New(discardLogger())

	var calls atomic.Int32
	bus.Subscribe(domain.EventMessageCreated, func(_ context.Context, ev domain.Event) error {
		if ev.GuildID != "guild-1" {
			t.Errorf("unexpected guild id: %s", ev.GuildID)
		}
		calls.Add(1)
		return nil
	})
	bus.Subscribe(domain.EventMessageCreated, func(_ context.Context, _ domain.Event) error {
		calls.Add(1)
		return nil
	})
	// Nil handler should be ignored safely.
	bus.Subscribe(domain.EventMessageCreated, nil)

	err := bus.Publish(context.Background(), domain.Event{
		ID:         "evt-1",
		Type:       domain.EventMessageCreated,
		GuildID:    "guild-1",
		OccurredAt: time.Now(),
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if calls.Load() != 2 {
		t.Fatalf("expected 2 handler invocations, got %d", calls.Load())
	}
}

func TestInMemoryBus_IsolatesErrorsAndRecoversPanics(t *testing.T) {
	t.Parallel()

	bus := eventbus.New(discardLogger())
	sentinel := errors.New("handler boom")
	var secondRan bool

	bus.Subscribe(domain.EventVoiceStateChanged, func(_ context.Context, _ domain.Event) error {
		panic("unexpected crash")
	})
	bus.Subscribe(domain.EventVoiceStateChanged, func(_ context.Context, _ domain.Event) error {
		secondRan = true
		return sentinel
	})

	err := bus.Publish(context.Background(), domain.Event{
		Type:    domain.EventVoiceStateChanged,
		GuildID: "guild-2",
	})
	if err == nil {
		t.Fatal("expected aggregated error, got nil")
	}
	if !errors.Is(err, sentinel) {
		t.Fatalf("expected error to wrap sentinel, got %v", err)
	}
	if !secondRan {
		t.Fatal("expected second handler to run even after first panicked")
	}
}

func TestInMemoryBus_CancelledContext(t *testing.T) {
	t.Parallel()

	bus := eventbus.New(nil)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	err := bus.Publish(ctx, domain.Event{Type: domain.EventReactionAdded})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}

func TestInMemoryBus_ConcurrentPublishSubscribe(t *testing.T) {
	t.Parallel()

	bus := eventbus.New(discardLogger())
	var count atomic.Int64
	var wg sync.WaitGroup

	for range 10 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			bus.Subscribe(domain.EventMessageCreated, func(_ context.Context, _ domain.Event) error {
				count.Add(1)
				return nil
			})
		}()
	}

	for range 20 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_ = bus.Publish(context.Background(), domain.Event{Type: domain.EventMessageCreated})
		}()
	}

	wg.Wait()
	if count.Load() == 0 {
		t.Fatal("expected at least some concurrent deliveries")
	}
}
