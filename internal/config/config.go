package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Config agrupa la configuración tipada de la aplicación.
type Config struct {
	DiscordToken   string
	DiscordAppID   string
	TestGuildID    string
	LogLevel       string
	StorageDriver  string
	SQLitePath     string
	Lavalink       LavalinkConfig
	Scoring        ScoringConfig
	RequireSecrets bool
}

// LavalinkConfig controla la conexión al nodo Lavalink v4 + LavaSrc.
type LavalinkConfig struct {
	Enabled  bool
	Host     string
	Password string
	Secure   bool
}

// ScoringConfig controla las reglas del sistema de puntuación y subida de audios.
type ScoringConfig struct {
	MessagePoints      int
	MessageCooldownSec int
	ReactionPoints     int
	VoiceMinutePoints  int
	AudioUploadCost    int
	DailyCap           int
}

// LoadFromEnv carga la configuración desde variables de entorno con valores por defecto seguros.
func LoadFromEnv() (Config, error) {
	cfg := Config{
		DiscordToken:   strings.TrimSpace(os.Getenv("DISCORD_BOT_TOKEN")),
		DiscordAppID:   strings.TrimSpace(os.Getenv("DISCORD_APP_ID")),
		TestGuildID:    strings.TrimSpace(os.Getenv("DISCORD_TEST_GUILD_ID")),
		LogLevel:       getEnvOrDefault("LOG_LEVEL", "info"),
		StorageDriver:  getEnvOrDefault("STORAGE_DRIVER", "memory"),
		SQLitePath:     getEnvOrDefault("SQLITE_PATH", "./data/bot.db"),
		RequireSecrets: getEnvBool("REQUIRE_DISCORD_SECRETS", false),
		Lavalink: LavalinkConfig{
			Enabled:  getEnvBool("LAVALINK_ENABLED", false),
			Host:     getEnvOrDefault("LAVALINK_HOST", "lavalink:2333"),
			Password: getEnvOrDefault("LAVALINK_PASSWORD", "youshallnotpass"),
			Secure:   getEnvBool("LAVALINK_SECURE", false),
		},
		Scoring: ScoringConfig{
			MessagePoints:      getEnvInt("SCORING_MESSAGE_POINTS", 5),
			MessageCooldownSec: getEnvInt("SCORING_MESSAGE_COOLDOWN_SEC", 60),
			ReactionPoints:     getEnvInt("SCORING_REACTION_POINTS", 3),
			VoiceMinutePoints:  getEnvInt("SCORING_VOICE_MINUTE_POINTS", 1),
			AudioUploadCost:    getEnvInt("SCORING_AUDIO_UPLOAD_COST", 100),
			DailyCap:           getEnvInt("SCORING_DAILY_CAP", 500),
		},
	}

	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

// Validate comprueba invariantes de configuración antes de iniciar el bot.
func (c Config) Validate() error {
	if c.RequireSecrets && c.DiscordToken == "" {
		return fmt.Errorf("DISCORD_BOT_TOKEN is required when REQUIRE_DISCORD_SECRETS=true")
	}
	if c.Scoring.AudioUploadCost <= 0 {
		return fmt.Errorf("SCORING_AUDIO_UPLOAD_COST must be positive")
	}
	if c.Scoring.DailyCap <= 0 {
		return fmt.Errorf("SCORING_DAILY_CAP must be positive")
	}
	if c.Lavalink.Enabled && strings.TrimSpace(c.Lavalink.Host) == "" {
		return fmt.Errorf("LAVALINK_HOST is required when LAVALINK_ENABLED=true")
	}
	return nil
}

func getEnvOrDefault(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(raw)
	if err != nil {
		return fallback
	}
	return parsed
}

func getEnvBool(key string, fallback bool) bool {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback
	}
	parsed, err := strconv.ParseBool(raw)
	if err != nil {
		return fallback
	}
	return parsed
}
