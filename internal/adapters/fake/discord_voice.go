package fake

import (
	"context"
	"sync"
	"time"

	"github.com/gmendez290492/discord-bot-go/internal/domain"
	"github.com/gmendez290492/discord-bot-go/internal/ports"
)

// MuteAction registra una llamada de muteo/desmuteo realizada por el bot.
type MuteAction struct {
	GuildID string
	UserID  string
	Muted   bool
}

// DiscordVoice simulan estado de canales de voz de Discord y dispara eventos hacia el EventBus.
type DiscordVoice struct {
	mu           sync.RWMutex
	participants map[string]map[string]domain.VoiceParticipant // guild:channel -> userID -> participant
	userChannel  map[string]string                             // guild:user -> channelID
	actions      []MuteAction
	failUsers    map[string]error
	bus          ports.EventBus
}

// NewDiscordVoice crea un simulador de voz de Discord para pruebas E2E.
func NewDiscordVoice(bus ports.EventBus) *DiscordVoice {
	return &DiscordVoice{
		participants: make(map[string]map[string]domain.VoiceParticipant),
		userChannel:  make(map[string]string),
		failUsers:    make(map[string]error),
		bus:          bus,
	}
}

// SetFailUser inyecta un error simulado para un usuario concreto.
func (f *DiscordVoice) SetFailUser(userID string, err error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.failUsers[userID] = err
}

// JoinChannel conecta un usuario a un canal y emite EventVoiceStateChanged.
func (f *DiscordVoice) JoinChannel(ctx context.Context, guildID, channelID string, p domain.VoiceParticipant) error {
	f.mu.Lock()
	uKey := guildID + ":" + p.UserID
	oldChannel := f.userChannel[uKey]
	if oldChannel != "" {
		delete(f.participants[guildID+":"+oldChannel], p.UserID)
	}
	cKey := guildID + ":" + channelID
	if f.participants[cKey] == nil {
		f.participants[cKey] = make(map[string]domain.VoiceParticipant)
	}
	f.participants[cKey][p.UserID] = p
	f.userChannel[uKey] = channelID
	f.mu.Unlock()

	if f.bus == nil {
		return nil
	}
	return f.bus.Publish(ctx, domain.Event{
		Type:       domain.EventVoiceStateChanged,
		GuildID:    guildID,
		OccurredAt: time.Now(),
		Payload: domain.VoiceStateChangedPayload{
			GuildID:      guildID,
			UserID:       p.UserID,
			RoleIDs:      p.RoleIDs,
			OldChannelID: oldChannel,
			NewChannelID: channelID,
			ServerMuted:  p.ServerMuted,
			IsBot:        p.IsBot,
		},
	})
}

// LeaveChannel desconecta a un usuario del canal de voz actual.
func (f *DiscordVoice) LeaveChannel(ctx context.Context, guildID, userID string) error {
	f.mu.Lock()
	uKey := guildID + ":" + userID
	oldChannel := f.userChannel[uKey]
	var prev domain.VoiceParticipant
	if oldChannel != "" {
		prev = f.participants[guildID+":"+oldChannel][userID]
		delete(f.participants[guildID+":"+oldChannel], userID)
		delete(f.userChannel, uKey)
	}
	f.mu.Unlock()

	if f.bus == nil || oldChannel == "" {
		return nil
	}
	return f.bus.Publish(ctx, domain.Event{
		Type:       domain.EventVoiceStateChanged,
		GuildID:    guildID,
		OccurredAt: time.Now(),
		Payload: domain.VoiceStateChangedPayload{
			GuildID:      guildID,
			UserID:       userID,
			RoleIDs:      prev.RoleIDs,
			OldChannelID: oldChannel,
			NewChannelID: "",
			ServerMuted:  prev.ServerMuted,
			IsBot:        prev.IsBot,
		},
	})
}

func (f *DiscordVoice) ListChannelParticipants(_ context.Context, guildID, channelID string) ([]domain.VoiceParticipant, error) {
	f.mu.RLock()
	defer f.mu.RUnlock()
	ch := f.participants[guildID+":"+channelID]
	out := make([]domain.VoiceParticipant, 0, len(ch))
	for _, p := range ch {
		out = append(out, p)
	}
	return out, nil
}

func (f *DiscordVoice) SetServerMute(_ context.Context, guildID, userID string, muted bool) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err, ok := f.failUsers[userID]; ok {
		return err
	}
	if chID, ok := f.userChannel[guildID+":"+userID]; ok {
		cKey := guildID + ":" + chID
		if p, exists := f.participants[cKey][userID]; exists {
			p.ServerMuted = muted
			f.participants[cKey][userID] = p
		}
	}
	f.actions = append(f.actions, MuteAction{GuildID: guildID, UserID: userID, Muted: muted})
	return nil
}

// IsMuted consulta el estado actual de silencio de un usuario en el simulador.
func (f *DiscordVoice) IsMuted(guildID, userID string) bool {
	f.mu.RLock()
	defer f.mu.RUnlock()
	chID, ok := f.userChannel[guildID+":"+userID]
	if !ok {
		return false
	}
	return f.participants[guildID+":"+chID][userID].ServerMuted
}

// Actions devuelve el historial de acciones de muteo/desmuteo ejecutadas.
func (f *DiscordVoice) Actions() []MuteAction {
	f.mu.RLock()
	defer f.mu.RUnlock()
	out := make([]MuteAction, len(f.actions))
	copy(out, f.actions)
	return out
}
