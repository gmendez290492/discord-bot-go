package ports

import (
	"context"

	"github.com/gmendez290492/discord-bot-go/internal/domain"
)

// VoiceModerator abstrae las operaciones de voz sobre Discord REST/Gateway.
type VoiceModerator interface {
	ListChannelParticipants(ctx context.Context, guildID, channelID string) ([]domain.VoiceParticipant, error)
	SetServerMute(ctx context.Context, guildID, userID string, muted bool) error
}

// LectureRepository persiste las sesiones activas de Modo Ponencia Virtual.
type LectureRepository interface {
	Save(ctx context.Context, session *domain.LectureSession) error
	GetByChannel(ctx context.Context, guildID, channelID string) (*domain.LectureSession, error)
	Delete(ctx context.Context, guildID, channelID string) error
	ListByGuild(ctx context.Context, guildID string) ([]*domain.LectureSession, error)
}
