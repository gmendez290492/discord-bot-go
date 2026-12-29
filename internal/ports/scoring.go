package ports

import (
	"context"

	"github.com/gmendez290492/discord-bot-go/internal/domain"
)

// ScoreRepository persiste balances y rankings de usuarios por servidor.
type ScoreRepository interface {
	GetOrCreate(ctx context.Context, guildID, userID string) (*domain.UserScore, error)
	Save(ctx context.Context, score *domain.UserScore) error
	TopByGuild(ctx context.Context, guildID string, limit int) ([]*domain.UserScore, error)
}

// SoundboardUploader abstrae la subida de audios a la Guild Soundboard API de Discord.
type SoundboardUploader interface {
	UploadSound(ctx context.Context, req domain.CustomSoundRequest) (domain.UploadedSound, error)
}

// SoundAuditRepository registra el historial de audios subidos por los usuarios.
type SoundAuditRepository interface {
	RecordUpload(ctx context.Context, sound domain.UploadedSound) error
	ListByGuild(ctx context.Context, guildID string) ([]domain.UploadedSound, error)
}
