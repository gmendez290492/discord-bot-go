package domain

import (
	"fmt"
	"strings"
	"time"
)

const (
	MaxSoundboardBytes    = 512 * 1024 // 512 KB límite oficial de Discord Soundboard
	MaxSoundboardDuration = 5200 * time.Millisecond
	MinSoundboardNameLen  = 2
	MaxSoundboardNameLen  = 32
)

// AudioFormat identifica los formatos de audio soportados por Discord Soundboard.
type AudioFormat string

const (
	AudioFormatMP3 AudioFormat = "mp3"
	AudioFormatOGG AudioFormat = "ogg"
)

// MIMEType devuelve el tipo MIME para construir el Data URI Base64 requerido por Discord.
func (f AudioFormat) MIMEType() (string, error) {
	switch f {
	case AudioFormatMP3:
		return "audio/mpeg", nil
	case AudioFormatOGG:
		return "audio/ogg", nil
	default:
		return "", fmt.Errorf("unsupported audio format %q: %w", f, ErrAudioValidation)
	}
}

// ScoringRules agrupa las reglas de negocio configurables de puntuación y canje.
type ScoringRules struct {
	MessagePoints   int
	MessageCooldown time.Duration
	ReactionPoints  int
	AudioUploadCost int
	DailyCap        int
}

// DefaultScoringRules devuelve reglas equilibradas con protección anti-spam.
func DefaultScoringRules() ScoringRules {
	return ScoringRules{
		MessagePoints:   5,
		MessageCooldown: 60 * time.Second,
		ReactionPoints:  3,
		AudioUploadCost: 100,
		DailyCap:        500,
	}
}

// UserScore mantiene el balance y métricas anti-abuso de un usuario en un servidor.
type UserScore struct {
	GuildID        string
	UserID         string
	Balance        int
	TotalEarned    int
	DailyEarned    int
	DailyResetDate string // YYYY-MM-DD en UTC
	LastMessageAt  time.Time
	SoundsUploaded int
}

// AddPoints suma puntos respetando el tope diario (reseteado cada día UTC) y devuelve los puntos aplicados.
func (u *UserScore) AddPoints(points, dailyCap int, now time.Time) int {
	if points <= 0 {
		return 0
	}
	today := now.UTC().Format("2006-01-02")
	if u.DailyResetDate != today {
		u.DailyResetDate = today
		u.DailyEarned = 0
	}

	if dailyCap > 0 {
		remaining := dailyCap - u.DailyEarned
		if remaining <= 0 {
			return 0
		}
		if points > remaining {
			points = remaining
		}
	}

	u.Balance += points
	u.TotalEarned += points
	u.DailyEarned += points
	return points
}

// SpendPoints descuenta el costo de una recompensa si hay saldo suficiente.
func (u *UserScore) SpendPoints(cost int) error {
	if cost <= 0 {
		return ErrInvalidInput
	}
	if u.Balance < cost {
		return fmt.Errorf("balance %d < cost %d: %w", u.Balance, cost, ErrInsufficientPoints)
	}
	u.Balance -= cost
	return nil
}

// RefundPoints revierte un descuento cuando la operación externa falla.
func (u *UserScore) RefundPoints(amount int) {
	if amount > 0 {
		u.Balance += amount
	}
}

// Clone devuelve una copia del registro de usuario.
func (u *UserScore) Clone() *UserScore {
	if u == nil {
		return nil
	}
	cp := *u
	return &cp
}

// CustomSoundRequest contiene los datos de un audio personalizado que el usuario desea subir.
type CustomSoundRequest struct {
	GuildID   string
	UserID    string
	Name      string
	Format    AudioFormat
	EmojiName string
	Volume    float64
	Duration  time.Duration
	Data      []byte
}

// Validate comprueba todas las reglas de Discord Soundboard antes de consumir la API REST.
func (r CustomSoundRequest) Validate() error {
	if r.GuildID == "" || r.UserID == "" {
		return fmt.Errorf("guild_id and user_id are required: %w", ErrInvalidInput)
	}
	name := strings.TrimSpace(r.Name)
	if len(name) < MinSoundboardNameLen || len(name) > MaxSoundboardNameLen {
		return fmt.Errorf("sound name length must be between %d and %d chars: %w", MinSoundboardNameLen, MaxSoundboardNameLen, ErrAudioValidation)
	}
	if _, err := r.Format.MIMEType(); err != nil {
		return err
	}
	if len(r.Data) == 0 || len(r.Data) > MaxSoundboardBytes {
		return fmt.Errorf("sound size %d bytes outside [1, %d]: %w", len(r.Data), MaxSoundboardBytes, ErrAudioValidation)
	}
	if r.Duration <= 0 || r.Duration > MaxSoundboardDuration {
		return fmt.Errorf("sound duration %s exceeds maximum %s: %w", r.Duration, MaxSoundboardDuration, ErrAudioValidation)
	}
	if r.Volume < 0 || r.Volume > 1 {
		return fmt.Errorf("volume %.2f must be in [0, 1]: %w", r.Volume, ErrAudioValidation)
	}
	return nil
}

// UploadedSound representa un audio subido exitosamente al Soundboard de un servidor.
type UploadedSound struct {
	SoundID     string
	GuildID     string
	UploadedBy  string
	Name        string
	EmojiName   string
	UploadedAt  time.Time
	PointsSpent int
}

// SoundUploadedPayload es el evento publicado tras subir un audio personalizado.
type SoundUploadedPayload struct {
	Sound UploadedSound
}
