package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/gmendez290492/discord-bot-go/internal/adapters/fake"
	"github.com/gmendez290492/discord-bot-go/internal/adapters/storage"
	"github.com/gmendez290492/discord-bot-go/internal/application/eventbus"
	"github.com/gmendez290492/discord-bot-go/internal/application/lecture"
	"github.com/gmendez290492/discord-bot-go/internal/config"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))

	cfg, err := config.LoadFromEnv()
	if err != nil {
		logger.Error("failed to load configuration", slog.Any("error", err))
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	bus := eventbus.New(logger)
	lectureRepo := storage.NewMemoryLectureRepo()
	voiceAdapter := fake.NewDiscordVoice(bus)
	lectureSvc := lecture.NewService(voiceAdapter, lectureRepo, logger)
	lectureSvc.RegisterEventHandlers(bus)

	logger.Info("discord-bot-go initialized",
		slog.String("storage_driver", cfg.StorageDriver),
		slog.Bool("lavalink_enabled", cfg.Lavalink.Enabled),
		slog.Bool("discord_token_configured", cfg.DiscordToken != ""),
	)

	if cfg.DiscordToken == "" {
		logger.Warn("DISCORD_BOT_TOKEN no configurado; revisa docs/REQUIREMENTS.md para conectar con Discord")
		return
	}

	<-ctx.Done()
	logger.Info("shutting down gracefully")
}
