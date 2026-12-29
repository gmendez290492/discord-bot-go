package e2e_test

import (
	"context"
	"io"
	"log/slog"
	"testing"

	"github.com/gmendez290492/discord-bot-go/internal/adapters/fake"
	"github.com/gmendez290492/discord-bot-go/internal/adapters/storage"
	"github.com/gmendez290492/discord-bot-go/internal/application/eventbus"
	"github.com/gmendez290492/discord-bot-go/internal/application/lecture"
	"github.com/gmendez290492/discord-bot-go/internal/domain"
)

func TestLectureModeLifecycle_E2E(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	bus := eventbus.New(logger)
	discordVoice := fake.NewDiscordVoice(bus)
	repo := storage.NewMemoryLectureRepo()
	service := lecture.NewService(discordVoice, repo, logger)
	service.RegisterEventHandlers(bus)

	// 1. Usuarios ya presentes antes de iniciar la ponencia.
	if err := discordVoice.JoinChannel(ctx, "guild-conf", "auditorio", domain.VoiceParticipant{UserID: "ponente-principal"}); err != nil {
		t.Fatalf("join ponente: %v", err)
	}
	if err := discordVoice.JoinChannel(ctx, "guild-conf", "auditorio", domain.VoiceParticipant{UserID: "oyente-1"}); err != nil {
		t.Fatalf("join oyente-1: %v", err)
	}

	// 2. Inicia ponencia virtual permitiendo solo a ponente-principal y al organizador.
	session, err := service.StartLecture(ctx, lecture.StartLectureInput{
		GuildID:      "guild-conf",
		ChannelID:    "auditorio",
		StartedBy:    "organizador",
		AllowedUsers: []string{"ponente-principal"},
	})
	if err != nil {
		t.Fatalf("start lecture: %v", err)
	}
	if len(session.MutedByBotUser) != 1 {
		t.Fatalf("expected 1 muted attendee, got %d", len(session.MutedByBotUser))
	}

	// 3. Entra oyente-2 con la ponencia en curso -> auto-mute vía EventBus.
	if err := discordVoice.JoinChannel(ctx, "guild-conf", "auditorio", domain.VoiceParticipant{UserID: "oyente-2"}); err != nil {
		t.Fatalf("join oyente-2: %v", err)
	}
	if !discordVoice.IsMuted("guild-conf", "oyente-2") {
		t.Fatal("expected oyente-2 to be auto-muted on join")
	}

	// 4. Ronda de preguntas: se da la palabra a oyente-2 y luego se revoca.
	if err := service.AllowSpeaker(ctx, "guild-conf", "auditorio", "oyente-2"); err != nil {
		t.Fatalf("allow oyente-2: %v", err)
	}
	if discordVoice.IsMuted("guild-conf", "oyente-2") {
		t.Fatal("expected oyente-2 unmuted during Q&A")
	}
	if err := service.RevokeSpeaker(ctx, "guild-conf", "auditorio", "oyente-2"); err != nil {
		t.Fatalf("revoke oyente-2: %v", err)
	}
	if !discordVoice.IsMuted("guild-conf", "oyente-2") {
		t.Fatal("expected oyente-2 re-muted after Q&A")
	}

	// 5. oyente-1 cambia a sala de café -> se desmutea automáticamente.
	if err := discordVoice.JoinChannel(ctx, "guild-conf", "cafeteria", domain.VoiceParticipant{UserID: "oyente-1", ServerMuted: true}); err != nil {
		t.Fatalf("move oyente-1: %v", err)
	}
	if discordVoice.IsMuted("guild-conf", "oyente-1") {
		t.Fatal("expected oyente-1 unmuted after leaving lecture channel")
	}

	// 6. Termina la ponencia -> oyente-2 se desmutea y sesión se elimina.
	if err := service.StopLecture(ctx, "guild-conf", "auditorio"); err != nil {
		t.Fatalf("stop lecture: %v", err)
	}
	if discordVoice.IsMuted("guild-conf", "oyente-2") {
		t.Fatal("expected oyente-2 unmuted after lecture ends")
	}
}
