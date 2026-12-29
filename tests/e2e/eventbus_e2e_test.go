package e2e_test

import (
	"context"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/gmendez290492/discord-bot-go/internal/application/eventbus"
	"github.com/gmendez290492/discord-bot-go/internal/domain"
)

func TestEventBusPipeline_E2E(t *testing.T) {
	t.Parallel()

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	bus := eventbus.New(logger)

	var received []string
	bus.Subscribe(domain.EventVoiceStateChanged, func(_ context.Context, ev domain.Event) error {
		payload, ok := ev.Payload.(domain.VoiceStateChangedPayload)
		if !ok {
			t.Fatalf("unexpected payload type %T", ev.Payload)
		}
		received = append(received, payload.UserID)
		return nil
	})

	err := bus.Publish(context.Background(), domain.Event{
		ID:         "e2e-1",
		Type:       domain.EventVoiceStateChanged,
		GuildID:    "guild-e2e",
		OccurredAt: time.Now(),
		Payload: domain.VoiceStateChangedPayload{
			GuildID:      "guild-e2e",
			UserID:       "user-42",
			NewChannelID: "voice-1",
		},
	})
	if err != nil {
		t.Fatalf("unexpected error publishing e2e event: %v", err)
	}
	if len(received) != 1 || received[0] != "user-42" {
		t.Fatalf("expected user-42 event delivery, got %v", received)
	}
}
