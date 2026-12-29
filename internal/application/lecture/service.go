package lecture

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/gmendez290492/discord-bot-go/internal/domain"
	"github.com/gmendez290492/discord-bot-go/internal/ports"
)

const defaultMaxConcurrency = 4

// StartLectureInput define los parámetros para iniciar una ponencia virtual.
type StartLectureInput struct {
	GuildID      string
	ChannelID    string
	StartedBy    string
	AllowedUsers []string
	AllowedRoles []string
}

// Service orquesta los casos de uso y eventos del Modo Ponencia Virtual.
type Service struct {
	voice          ports.VoiceModerator
	repo           ports.LectureRepository
	logger         *slog.Logger
	now            func() time.Time
	maxConcurrency int
	channelLocks   sync.Map // key: guildID:channelID -> *sync.Mutex
}

// NewService crea una nueva instancia de lecture.Service.
func NewService(voice ports.VoiceModerator, repo ports.LectureRepository, logger *slog.Logger) *Service {
	if logger == nil {
		logger = slog.Default()
	}
	return &Service{
		voice:          voice,
		repo:           repo,
		logger:         logger,
		now:            time.Now,
		maxConcurrency: defaultMaxConcurrency,
	}
}

// RegisterEventHandlers suscribe el servicio a los eventos de voz en el EventBus.
func (s *Service) RegisterEventHandlers(bus ports.EventBus) {
	bus.Subscribe(domain.EventVoiceStateChanged, s.handleVoiceStateChanged)
}

// StartLecture activa el modo ponencia en un canal y silencia a todos excepto los permitidos.
func (s *Service) StartLecture(ctx context.Context, in StartLectureInput) (*domain.LectureSession, error) {
	unlock := s.lockChannel(in.GuildID, in.ChannelID)
	defer unlock()

	session, err := domain.NewLectureSession(in.GuildID, in.ChannelID, in.StartedBy, in.AllowedUsers, in.AllowedRoles, s.now())
	if err != nil {
		return nil, fmt.Errorf("create lecture session: %w", err)
	}

	existing, err := s.repo.GetByChannel(ctx, in.GuildID, in.ChannelID)
	if err == nil && existing != nil {
		return nil, fmt.Errorf("lecture already active in channel %s: %w", in.ChannelID, domain.ErrAlreadyExists)
	}
	if err != nil && !errors.Is(err, domain.ErrNotFound) {
		return nil, fmt.Errorf("check existing lecture: %w", err)
	}

	participants, err := s.voice.ListChannelParticipants(ctx, in.GuildID, in.ChannelID)
	if err != nil {
		return nil, fmt.Errorf("list channel participants: %w", err)
	}

	var toMute []string
	for _, p := range participants {
		if p.IsBot || p.ServerMuted || session.IsAllowed(p.UserID, p.RoleIDs) {
			continue
		}
		toMute = append(toMute, p.UserID)
	}

	muted, muteErr := s.applyMuteBatch(ctx, in.GuildID, toMute, true)
	for _, uid := range muted {
		session.MarkMutedByBot(uid)
	}

	if err := s.repo.Save(ctx, session); err != nil {
		return nil, fmt.Errorf("save lecture session: %w", err)
	}

	if muteErr != nil {
		s.logger.Warn("partial failure muting participants on lecture start",
			slog.String("guild_id", in.GuildID),
			slog.String("channel_id", in.ChannelID),
			slog.Any("error", muteErr),
		)
	}

	return session.Clone(), muteErr
}

// AllowSpeaker agrega un usuario a la lista blanca en vivo y lo desmutea si fue silenciado por el bot.
func (s *Service) AllowSpeaker(ctx context.Context, guildID, channelID, userID string) error {
	if guildID == "" || channelID == "" || userID == "" {
		return domain.ErrInvalidInput
	}
	unlock := s.lockChannel(guildID, channelID)
	defer unlock()

	session, err := s.repo.GetByChannel(ctx, guildID, channelID)
	if err != nil {
		return fmt.Errorf("get lecture session: %w", err)
	}

	session.AllowUser(userID)
	if session.WasMutedByBot(userID) {
		if err := s.voice.SetServerMute(ctx, guildID, userID, false); err != nil {
			return fmt.Errorf("unmute allowed speaker %s: %w", userID, err)
		}
		session.UnmarkMutedByBot(userID)
	}

	if err := s.repo.Save(ctx, session); err != nil {
		return fmt.Errorf("update lecture session: %w", err)
	}
	return nil
}

// RevokeSpeaker remueve un usuario de la lista blanca y lo vuelve a silenciar si sigue en el canal.
func (s *Service) RevokeSpeaker(ctx context.Context, guildID, channelID, userID string) error {
	if guildID == "" || channelID == "" || userID == "" {
		return domain.ErrInvalidInput
	}
	unlock := s.lockChannel(guildID, channelID)
	defer unlock()

	session, err := s.repo.GetByChannel(ctx, guildID, channelID)
	if err != nil {
		return fmt.Errorf("get lecture session: %w", err)
	}

	session.RevokeUser(userID)

	participants, err := s.voice.ListChannelParticipants(ctx, guildID, channelID)
	if err != nil {
		return fmt.Errorf("list channel participants: %w", err)
	}
	for _, p := range participants {
		if p.UserID == userID && !p.IsBot && !p.ServerMuted && !session.IsAllowed(p.UserID, p.RoleIDs) {
			if err := s.voice.SetServerMute(ctx, guildID, userID, true); err != nil {
				return fmt.Errorf("mute revoked speaker %s: %w", userID, err)
			}
			session.MarkMutedByBot(userID)
			break
		}
	}

	if err := s.repo.Save(ctx, session); err != nil {
		return fmt.Errorf("update lecture session: %w", err)
	}
	return nil
}

// StopLecture finaliza la ponencia y desmutea únicamente a quienes fueron silenciados por el bot.
func (s *Service) StopLecture(ctx context.Context, guildID, channelID string) error {
	if guildID == "" || channelID == "" {
		return domain.ErrInvalidInput
	}
	unlock := s.lockChannel(guildID, channelID)
	defer unlock()

	session, err := s.repo.GetByChannel(ctx, guildID, channelID)
	if err != nil {
		return fmt.Errorf("get lecture session: %w", err)
	}

	toUnmute := make([]string, 0, len(session.MutedByBotUser))
	for uid := range session.MutedByBotUser {
		toUnmute = append(toUnmute, uid)
	}

	_, unmuteErr := s.applyMuteBatch(ctx, guildID, toUnmute, false)

	if err := s.repo.Delete(ctx, guildID, channelID); err != nil {
		return fmt.Errorf("delete lecture session: %w", err)
	}

	return unmuteErr
}

// GetStatus devuelve la sesión activa de un canal.
func (s *Service) GetStatus(ctx context.Context, guildID, channelID string) (*domain.LectureSession, error) {
	if guildID == "" || channelID == "" {
		return nil, domain.ErrInvalidInput
	}
	session, err := s.repo.GetByChannel(ctx, guildID, channelID)
	if err != nil {
		return nil, fmt.Errorf("get lecture status: %w", err)
	}
	return session.Clone(), nil
}

func (s *Service) handleVoiceStateChanged(ctx context.Context, ev domain.Event) error {
	payload, ok := ev.Payload.(domain.VoiceStateChangedPayload)
	if !ok {
		return fmt.Errorf("invalid payload for %s: %w", ev.Type, domain.ErrInvalidInput)
	}
	if payload.IsBot {
		return nil
	}

	var errs []error

	// 1. Si salió de un canal que tenía ponencia activa, revertir silencio aplicado por el bot.
	if payload.OldChannelID != "" && payload.OldChannelID != payload.NewChannelID {
		if err := s.handleLeaveLectureChannel(ctx, payload); err != nil {
			errs = append(errs, err)
		}
	}

	// 2. Si entró a un canal con ponencia activa, aplicar silencio si no está en la lista blanca.
	if payload.NewChannelID != "" && payload.NewChannelID != payload.OldChannelID {
		if err := s.handleJoinLectureChannel(ctx, payload); err != nil {
			errs = append(errs, err)
		}
	}

	return errors.Join(errs...)
}

func (s *Service) handleJoinLectureChannel(ctx context.Context, p domain.VoiceStateChangedPayload) error {
	unlock := s.lockChannel(p.GuildID, p.NewChannelID)
	defer unlock()

	session, err := s.repo.GetByChannel(ctx, p.GuildID, p.NewChannelID)
	if errors.Is(err, domain.ErrNotFound) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("load lecture on join: %w", err)
	}

	if session.IsAllowed(p.UserID, p.RoleIDs) || p.ServerMuted {
		return nil
	}

	if err := s.voice.SetServerMute(ctx, p.GuildID, p.UserID, true); err != nil {
		return fmt.Errorf("mute joining attendee %s: %w", p.UserID, err)
	}

	session.MarkMutedByBot(p.UserID)
	if err := s.repo.Save(ctx, session); err != nil {
		return fmt.Errorf("persist muted attendee %s: %w", p.UserID, err)
	}
	return nil
}

func (s *Service) handleLeaveLectureChannel(ctx context.Context, p domain.VoiceStateChangedPayload) error {
	unlock := s.lockChannel(p.GuildID, p.OldChannelID)
	defer unlock()

	session, err := s.repo.GetByChannel(ctx, p.GuildID, p.OldChannelID)
	if errors.Is(err, domain.ErrNotFound) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("load lecture on leave: %w", err)
	}

	if !session.WasMutedByBot(p.UserID) {
		return nil
	}

	// Discord solo permite modificar Server Mute si el usuario sigue conectado a algún canal de voz.
	if p.NewChannelID != "" {
		if err := s.voice.SetServerMute(ctx, p.GuildID, p.UserID, false); err != nil {
			return fmt.Errorf("unmute leaving attendee %s: %w", p.UserID, err)
		}
	}

	session.UnmarkMutedByBot(p.UserID)
	if err := s.repo.Save(ctx, session); err != nil {
		return fmt.Errorf("persist unmuted attendee %s: %w", p.UserID, err)
	}
	return nil
}

func (s *Service) applyMuteBatch(ctx context.Context, guildID string, userIDs []string, muted bool) ([]string, error) {
	if len(userIDs) == 0 {
		return nil, nil
	}

	sem := make(chan struct{}, s.maxConcurrency)
	var (
		wg        sync.WaitGroup
		mu        sync.Mutex
		succeeded []string
		errs      []error
	)

	for _, uid := range userIDs {
		wg.Add(1)
		go func(targetUser string) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			if err := s.voice.SetServerMute(ctx, guildID, targetUser, muted); err != nil {
				mu.Lock()
				errs = append(errs, fmt.Errorf("set mute=%t user %s: %w", muted, targetUser, err))
				mu.Unlock()
				return
			}
			mu.Lock()
			succeeded = append(succeeded, targetUser)
			mu.Unlock()
		}(uid)
	}

	wg.Wait()
	return succeeded, errors.Join(errs...)
}

func (s *Service) lockChannel(guildID, channelID string) func() {
	key := guildID + ":" + channelID
	actual, _ := s.channelLocks.LoadOrStore(key, &sync.Mutex{})
	mu := actual.(*sync.Mutex)
	mu.Lock()
	return mu.Unlock
}
