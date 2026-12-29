package domain

import "time"

// EventType identifica de manera tipada el tipo de evento de dominio.
type EventType string

const (
	EventVoiceStateChanged EventType = "voice.state_changed"
	EventMessageCreated    EventType = "message.created"
	EventReactionAdded     EventType = "reaction.added"
	EventTrackRequested    EventType = "music.track_requested"
	EventSoundUploaded     EventType = "soundboard.sound_uploaded"
)

// Event representa un evento desacoplado de cualquier SDK de Discord.
type Event struct {
	ID         string
	Type       EventType
	GuildID    string
	OccurredAt time.Time
	Payload    any
}

// VoiceStateChangedPayload contiene los datos normalizados de un cambio de estado en canal de voz.
type VoiceStateChangedPayload struct {
	GuildID      string
	UserID       string
	RoleIDs      []string
	OldChannelID string
	NewChannelID string
	ServerMuted  bool
	SelfMuted    bool
	SelfDeafened bool
	IsBot        bool
}

// MessageCreatedPayload representa un mensaje enviado en un canal de texto.
type MessageCreatedPayload struct {
	GuildID   string
	ChannelID string
	MessageID string
	AuthorID  string
	IsBot     bool
}

// ReactionAddedPayload representa una reacción agregada a un mensaje.
type ReactionAddedPayload struct {
	GuildID         string
	ChannelID       string
	MessageID       string
	ReactorUserID   string
	MessageAuthorID string
	Emoji           string
	IsBot           bool
}
