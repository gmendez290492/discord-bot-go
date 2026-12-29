package lecture_test

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"

	"github.com/gmendez290492/discord-bot-go/internal/adapters/fake"
	"github.com/gmendez290492/discord-bot-go/internal/adapters/storage"
	"github.com/gmendez290492/discord-bot-go/internal/application/eventbus"
	"github.com/gmendez290492/discord-bot-go/internal/application/lecture"
	"github.com/gmendez290492/discord-bot-go/internal/domain"
)

func setupLecture(t *testing.T) (*lecture.Service, *fake.DiscordVoice, *eventbus.InMemoryBus) {
	t.Helper()
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	bus := eventbus.New(logger)
	voice := fake.NewDiscordVoice(bus)
	repo := storage.NewMemoryLectureRepo()
	svc := lecture.NewService(voice, repo, logger)
	svc.RegisterEventHandlers(bus)
	return svc, voice, bus
}

func TestStartLecture_MutesOnlyNonAllowedAndPreservesManualMutes(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	svc, voice, _ := setupLecture(t)

	_ = voice.JoinChannel(ctx, "g1", "vc-stage", domain.VoiceParticipant{UserID: "host"})
	_ = voice.JoinChannel(ctx, "g1", "vc-stage", domain.VoiceParticipant{UserID: "speaker-1"})
	_ = voice.JoinChannel(ctx, "g1", "vc-stage", domain.VoiceParticipant{UserID: "mod-role", RoleIDs: []string{"role-panelist"}})
	_ = voice.JoinChannel(ctx, "g1", "vc-stage", domain.VoiceParticipant{UserID: "attendee-1"})
	_ = voice.JoinChannel(ctx, "g1", "vc-stage", domain.VoiceParticipant{UserID: "already-muted", ServerMuted: true})
	_ = voice.JoinChannel(ctx, "g1", "vc-stage", domain.VoiceParticipant{UserID: "music-bot", IsBot: true})

	session, err := svc.StartLecture(ctx, lecture.StartLectureInput{
		GuildID:      "g1",
		ChannelID:    "vc-stage",
		StartedBy:    "host",
		AllowedUsers: []string{"speaker-1"},
		AllowedRoles: []string{"role-panelist"},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if voice.IsMuted("g1", "host") || voice.IsMuted("g1", "speaker-1") || voice.IsMuted("g1", "mod-role") || voice.IsMuted("g1", "music-bot") {
		t.Fatal("host, allowed speakers, allowed roles, and bots must not be muted")
	}
	if !voice.IsMuted("g1", "attendee-1") {
		t.Fatal("expected attendee-1 to be muted")
	}
	if !session.WasMutedByBot("attendee-1") {
		t.Fatal("expected attendee-1 to be tracked as muted by bot")
	}
	if session.WasMutedByBot("already-muted") {
		t.Fatal("pre-existing manual mute must not be tracked as muted by bot")
	}

	// Detener ponencia solo desmutea a attendee-1, manteniendo el mute manual previo.
	if err := svc.StopLecture(ctx, "g1", "vc-stage"); err != nil {
		t.Fatalf("stop lecture failed: %v", err)
	}
	if voice.IsMuted("g1", "attendee-1") {
		t.Fatal("expected attendee-1 to be unmuted after lecture stops")
	}
	if !voice.IsMuted("g1", "already-muted") {
		t.Fatal("expected manually muted user to stay muted")
	}
}

func TestLecture_AllowAndRevokeSpeakerLive(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	svc, voice, _ := setupLecture(t)

	_ = voice.JoinChannel(ctx, "g1", "vc-1", domain.VoiceParticipant{UserID: "host"})
	_ = voice.JoinChannel(ctx, "g1", "vc-1", domain.VoiceParticipant{UserID: "qa-user"})

	if _, err := svc.StartLecture(ctx, lecture.StartLectureInput{
		GuildID:   "g1",
		ChannelID: "vc-1",
		StartedBy: "host",
	}); err != nil {
		t.Fatalf("start failed: %v", err)
	}
	if !voice.IsMuted("g1", "qa-user") {
		t.Fatal("expected qa-user muted initially")
	}

	if err := svc.AllowSpeaker(ctx, "g1", "vc-1", "qa-user"); err != nil {
		t.Fatalf("allow speaker failed: %v", err)
	}
	if voice.IsMuted("g1", "qa-user") {
		t.Fatal("expected qa-user unmuted after AllowSpeaker")
	}

	if err := svc.RevokeSpeaker(ctx, "g1", "vc-1", "qa-user"); err != nil {
		t.Fatalf("revoke speaker failed: %v", err)
	}
	if !voice.IsMuted("g1", "qa-user") {
		t.Fatal("expected qa-user muted again after RevokeSpeaker")
	}
}

func TestLecture_DynamicJoinAndMoveOutChannel(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	svc, voice, _ := setupLecture(t)

	if _, err := svc.StartLecture(ctx, lecture.StartLectureInput{
		GuildID:      "g1",
		ChannelID:    "vc-stage",
		StartedBy:    "host",
		AllowedUsers: []string{"guest-speaker"},
	}); err != nil {
		t.Fatalf("start failed: %v", err)
	}

	// Un asistente normal entra tarde -> debe ser muteado automáticamente.
	if err := voice.JoinChannel(ctx, "g1", "vc-stage", domain.VoiceParticipant{UserID: "late-attendee"}); err != nil {
		t.Fatalf("join failed: %v", err)
	}
	if !voice.IsMuted("g1", "late-attendee") {
		t.Fatal("expected late attendee to be auto-muted")
	}

	// Un ponente entra tarde -> NO debe ser muteado.
	if err := voice.JoinChannel(ctx, "g1", "vc-stage", domain.VoiceParticipant{UserID: "guest-speaker"}); err != nil {
		t.Fatalf("guest speaker join failed: %v", err)
	}
	if voice.IsMuted("g1", "guest-speaker") {
		t.Fatal("expected allowed guest speaker to remain unmuted")
	}

	// El asistente se mueve a un canal normal -> debe desmutearse automáticamente.
	if err := voice.JoinChannel(ctx, "g1", "vc-lounge", domain.VoiceParticipant{UserID: "late-attendee", ServerMuted: true}); err != nil {
		t.Fatalf("move to lounge failed: %v", err)
	}
	if voice.IsMuted("g1", "late-attendee") {
		t.Fatal("expected attendee moving to normal channel to be auto-unmuted")
	}
}

func TestLecture_ValidationAndErrors(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	svc, voice, _ := setupLecture(t)

	if _, err := svc.StartLecture(ctx, lecture.StartLectureInput{}); !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput, got %v", err)
	}

	if _, err := svc.StartLecture(ctx, lecture.StartLectureInput{
		GuildID:   "g1",
		ChannelID: "vc-1",
		StartedBy: "host",
	}); err != nil {
		t.Fatalf("first start failed: %v", err)
	}

	// Duplicado en el mismo canal.
	if _, err := svc.StartLecture(ctx, lecture.StartLectureInput{
		GuildID:   "g1",
		ChannelID: "vc-1",
		StartedBy: "host",
	}); !errors.Is(err, domain.ErrAlreadyExists) {
		t.Fatalf("expected ErrAlreadyExists, got %v", err)
	}

	// Estado consultable.
	st, err := svc.GetStatus(ctx, "g1", "vc-1")
	if err != nil || st.ChannelID != "vc-1" {
		t.Fatalf("expected valid status, got %v, err=%v", st, err)
	}

	// Error al mutear un usuario con rol superior (403 simulado).
	permErr := errors.New("missing permissions")
	voice.SetFailUser("admin-user", permErr)
	err = voice.JoinChannel(ctx, "g1", "vc-1", domain.VoiceParticipant{UserID: "admin-user"})
	if !errors.Is(err, permErr) {
		t.Fatalf("expected permErr propagated through event bus, got %v", err)
	}
}
