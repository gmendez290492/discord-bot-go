package domain

import (
	"maps"
	"time"
)

// VoiceParticipant representa un usuario conectado a un canal de voz.
type VoiceParticipant struct {
	UserID      string
	RoleIDs     []string
	ServerMuted bool
	IsBot       bool
}

// LectureSession representa una sesión activa de Modo Ponencia Virtual en un canal de voz.
type LectureSession struct {
	GuildID        string
	ChannelID      string
	StartedBy      string
	StartedAt      time.Time
	AllowedUsers   map[string]struct{}
	AllowedRoles   map[string]struct{}
	MutedByBotUser map[string]struct{}
}

// NewLectureSession crea una sesión válida con copias defensivas de las listas blancas.
func NewLectureSession(guildID, channelID, startedBy string, allowedUsers, allowedRoles []string, now time.Time) (*LectureSession, error) {
	if guildID == "" || channelID == "" || startedBy == "" {
		return nil, ErrInvalidInput
	}

	users := make(map[string]struct{}, len(allowedUsers)+1)
	for _, u := range allowedUsers {
		if u != "" {
			users[u] = struct{}{}
		}
	}
	// Quien inicia la ponencia queda automáticamente exento de silencio.
	users[startedBy] = struct{}{}

	roles := make(map[string]struct{}, len(allowedRoles))
	for _, r := range allowedRoles {
		if r != "" {
			roles[r] = struct{}{}
		}
	}

	return &LectureSession{
		GuildID:        guildID,
		ChannelID:      channelID,
		StartedBy:      startedBy,
		StartedAt:      now,
		AllowedUsers:   users,
		AllowedRoles:   roles,
		MutedByBotUser: make(map[string]struct{}),
	}, nil
}

// IsAllowed determina si un usuario puede hablar sin ser silenciado durante la ponencia.
func (s *LectureSession) IsAllowed(userID string, roleIDs []string) bool {
	if _, ok := s.AllowedUsers[userID]; ok {
		return true
	}
	for _, r := range roleIDs {
		if _, ok := s.AllowedRoles[r]; ok {
			return true
		}
	}
	return false
}

// AllowUser agrega un usuario a la lista blanca de ponentes.
func (s *LectureSession) AllowUser(userID string) {
	if userID == "" {
		return
	}
	s.AllowedUsers[userID] = struct{}{}
}

// RevokeUser retira a un usuario de la lista blanca de ponentes.
func (s *LectureSession) RevokeUser(userID string) {
	delete(s.AllowedUsers, userID)
}

// MarkMutedByBot registra que el bot aplicó Server Mute a este usuario.
func (s *LectureSession) MarkMutedByBot(userID string) {
	s.MutedByBotUser[userID] = struct{}{}
}

// UnmarkMutedByBot elimina el registro de silencio aplicado por el bot.
func (s *LectureSession) UnmarkMutedByBot(userID string) {
	delete(s.MutedByBotUser, userID)
}

// WasMutedByBot indica si el usuario fue silenciado por esta sesión de ponencia.
func (s *LectureSession) WasMutedByBot(userID string) bool {
	_, ok := s.MutedByBotUser[userID]
	return ok
}

// Clone devuelve una copia profunda segura para almacenamiento concurrente.
func (s *LectureSession) Clone() *LectureSession {
	if s == nil {
		return nil
	}
	return &LectureSession{
		GuildID:        s.GuildID,
		ChannelID:      s.ChannelID,
		StartedBy:      s.StartedBy,
		StartedAt:      s.StartedAt,
		AllowedUsers:   maps.Clone(s.AllowedUsers),
		AllowedRoles:   maps.Clone(s.AllowedRoles),
		MutedByBotUser: maps.Clone(s.MutedByBotUser),
	}
}
