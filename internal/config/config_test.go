package config_test

import (
	"testing"

	"github.com/gmendez290492/discord-bot-go/internal/config"
)

func TestLoadFromEnv_Defaults(t *testing.T) {
	t.Setenv("DISCORD_BOT_TOKEN", "")
	t.Setenv("REQUIRE_DISCORD_SECRETS", "false")
	t.Setenv("SCORING_AUDIO_UPLOAD_COST", "")

	cfg, err := config.LoadFromEnv()
	if err != nil {
		t.Fatalf("expected valid default config, got %v", err)
	}
	if cfg.LogLevel != "info" {
		t.Errorf("expected default log level info, got %s", cfg.LogLevel)
	}
	if cfg.Scoring.AudioUploadCost != 100 {
		t.Errorf("expected default upload cost 100, got %d", cfg.Scoring.AudioUploadCost)
	}
}

func TestLoadFromEnv_ValidationErrors(t *testing.T) {
	tests := []struct {
		name string
		env  map[string]string
	}{
		{
			name: "missing token when secrets required",
			env: map[string]string{
				"REQUIRE_DISCORD_SECRETS": "true",
				"DISCORD_BOT_TOKEN":       "",
			},
		},
		{
			name: "non-positive audio upload cost",
			env: map[string]string{
				"SCORING_AUDIO_UPLOAD_COST": "0",
			},
		},
		{
			name: "non-positive daily cap",
			env: map[string]string{
				"SCORING_DAILY_CAP": "-10",
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			for k, v := range tc.env {
				t.Setenv(k, v)
			}
			if _, err := config.LoadFromEnv(); err == nil {
				t.Fatalf("expected error for case %s, got nil", tc.name)
			}
		})
	}
}
