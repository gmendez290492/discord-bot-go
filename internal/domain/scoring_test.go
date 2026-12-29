package domain_test

import (
	"errors"
	"testing"
	"time"

	"github.com/gmendez290492/discord-bot-go/internal/domain"
)

func TestUserScore_DailyCapSpendAndRefund(t *testing.T) {
	t.Parallel()

	day1 := time.Date(2026, 12, 28, 12, 0, 0, 0, time.UTC)
	day2 := day1.Add(24 * time.Hour)

	u := &domain.UserScore{GuildID: "g1", UserID: "u1"}
	if got := u.AddPoints(60, 100, day1); got != 60 {
		t.Fatalf("expected 60 points, got %d", got)
	}
	// Tope diario en 100: solo debe acreditar 40 más.
	if got := u.AddPoints(60, 100, day1); got != 40 {
		t.Fatalf("expected capped 40 points, got %d", got)
	}
	if got := u.AddPoints(10, 100, day1); got != 0 {
		t.Fatalf("expected 0 points once daily cap reached, got %d", got)
	}
	// Nuevo día UTC reinicia el tope diario.
	if got := u.AddPoints(20, 100, day2); got != 20 {
		t.Fatalf("expected 20 points on new day, got %d", got)
	}

	if err := u.SpendPoints(200); !errors.Is(err, domain.ErrInsufficientPoints) {
		t.Fatalf("expected ErrInsufficientPoints, got %v", err)
	}
	if err := u.SpendPoints(100); err != nil || u.Balance != 20 {
		t.Fatalf("expected balance 20 after spending 100, got %d, err=%v", u.Balance, err)
	}
	u.RefundPoints(100)
	if u.Balance != 120 {
		t.Fatalf("expected balance 120 after refund, got %d", u.Balance)
	}
}

func TestCustomSoundRequest_Validate(t *testing.T) {
	t.Parallel()

	validData := []byte("ID3fake-mp3-bytes")
	tests := []struct {
		name    string
		req     domain.CustomSoundRequest
		wantErr error
	}{
		{
			name: "valid mp3",
			req: domain.CustomSoundRequest{
				GuildID: "g1", UserID: "u1", Name: "Aplauso",
				Format: domain.AudioFormatMP3, Volume: 0.8, Duration: 3 * time.Second, Data: validData,
			},
		},
		{
			name: "valid ogg",
			req: domain.CustomSoundRequest{
				GuildID: "g1", UserID: "u1", Name: "Tada",
				Format: domain.AudioFormatOGG, Volume: 1.0, Duration: 5 * time.Second, Data: validData,
			},
		},
		{
			name: "name too short",
			req: domain.CustomSoundRequest{
				GuildID: "g1", UserID: "u1", Name: "A",
				Format: domain.AudioFormatMP3, Volume: 0.8, Duration: 2 * time.Second, Data: validData,
			},
			wantErr: domain.ErrAudioValidation,
		},
		{
			name: "unsupported wav format",
			req: domain.CustomSoundRequest{
				GuildID: "g1", UserID: "u1", Name: "Clip",
				Format: "wav", Volume: 0.8, Duration: 2 * time.Second, Data: validData,
			},
			wantErr: domain.ErrAudioValidation,
		},
		{
			name: "exceeds 512KB",
			req: domain.CustomSoundRequest{
				GuildID: "g1", UserID: "u1", Name: "BigClip",
				Format: domain.AudioFormatMP3, Volume: 0.8, Duration: 2 * time.Second, Data: make([]byte, domain.MaxSoundboardBytes+1),
			},
			wantErr: domain.ErrAudioValidation,
		},
		{
			name: "exceeds 5.2s duration",
			req: domain.CustomSoundRequest{
				GuildID: "g1", UserID: "u1", Name: "LongClip",
				Format: domain.AudioFormatMP3, Volume: 0.8, Duration: 6 * time.Second, Data: validData,
			},
			wantErr: domain.ErrAudioValidation,
		},
		{
			name: "volume out of range",
			req: domain.CustomSoundRequest{
				GuildID: "g1", UserID: "u1", Name: "LoudClip",
				Format: domain.AudioFormatMP3, Volume: 1.5, Duration: 2 * time.Second, Data: validData,
			},
			wantErr: domain.ErrAudioValidation,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.req.Validate()
			if tc.wantErr == nil && err != nil {
				t.Fatalf("expected nil error, got %v", err)
			}
			if tc.wantErr != nil && !errors.Is(err, tc.wantErr) {
				t.Fatalf("expected %v, got %v", tc.wantErr, err)
			}
		})
	}
}
