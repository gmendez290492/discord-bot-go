package scoring

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/gmendez290492/discord-bot-go/internal/domain"
	"github.com/gmendez290492/discord-bot-go/internal/ports"
)

// Service orquesta el sistema de puntuación por interacciones y la subida de audios personalizados.
type Service struct {
	scores    ports.ScoreRepository
	uploader  ports.SoundboardUploader
	audit     ports.SoundAuditRepository
	bus       ports.EventBus
	rules     domain.ScoringRules
	logger    *slog.Logger
	now       func() time.Time
	userLocks sync.Map // key: guildID:userID -> *sync.Mutex
}

// NewService crea una instancia de scoring.Service con reglas y dependencias inyectadas.
func NewService(
	scores ports.ScoreRepository,
	uploader ports.SoundboardUploader,
	audit ports.SoundAuditRepository,
	bus ports.EventBus,
	rules domain.ScoringRules,
	logger *slog.Logger,
) *Service {
	if logger == nil {
		logger = slog.Default()
	}
	return &Service{
		scores:   scores,
		uploader: uploader,
		audit:    audit,
		bus:      bus,
		rules:    rules,
		logger:   logger,
		now:      time.Now,
	}
}

// SetClock permite controlar el reloj en pruebas unitarias y E2E.
func (s *Service) SetClock(fn func() time.Time) {
	if fn != nil {
		s.now = fn
	}
}

// RegisterEventHandlers suscribe el motor de puntos a eventos de mensajes y reacciones.
func (s *Service) RegisterEventHandlers(bus ports.EventBus) {
	bus.Subscribe(domain.EventMessageCreated, s.handleMessageCreated)
	bus.Subscribe(domain.EventReactionAdded, s.handleReactionAdded)
}

// GetBalance consulta la puntuación actual de un usuario.
func (s *Service) GetBalance(ctx context.Context, guildID, userID string) (*domain.UserScore, error) {
	if guildID == "" || userID == "" {
		return nil, domain.ErrInvalidInput
	}
	return s.scores.GetOrCreate(ctx, guildID, userID)
}

// Leaderboard devuelve el top de usuarios ordenados por puntos totales/balance.
func (s *Service) Leaderboard(ctx context.Context, guildID string, limit int) ([]*domain.UserScore, error) {
	if guildID == "" || limit <= 0 {
		return nil, domain.ErrInvalidInput
	}
	return s.scores.TopByGuild(ctx, guildID, limit)
}

// UploadCustomSound valida el audio, cobra puntos de forma atómica y sube el sonido al Soundboard de Discord.
func (s *Service) UploadCustomSound(ctx context.Context, req domain.CustomSoundRequest) (domain.UploadedSound, error) {
	if err := req.Validate(); err != nil {
		return domain.UploadedSound{}, err
	}

	unlock := s.lockUser(req.GuildID, req.UserID)
	defer unlock()

	score, err := s.scores.GetOrCreate(ctx, req.GuildID, req.UserID)
	if err != nil {
		return domain.UploadedSound{}, fmt.Errorf("load user score: %w", err)
	}

	if err := score.SpendPoints(s.rules.AudioUploadCost); err != nil {
		return domain.UploadedSound{}, err
	}
	if err := s.scores.Save(ctx, score); err != nil {
		return domain.UploadedSound{}, fmt.Errorf("persist point deduction: %w", err)
	}

	uploaded, uploadErr := s.uploader.UploadSound(ctx, req)
	if uploadErr != nil {
		// Rollback atómico para evitar pérdida de puntos si Discord rechaza la subida.
		score.RefundPoints(s.rules.AudioUploadCost)
		if refundErr := s.scores.Save(ctx, score); refundErr != nil {
			s.logger.Error("failed to refund points after sound upload error",
				slog.String("guild_id", req.GuildID),
				slog.String("user_id", req.UserID),
				slog.Any("refund_error", refundErr),
			)
		}
		return domain.UploadedSound{}, fmt.Errorf("upload custom sound to discord: %w", uploadErr)
	}

	uploaded.PointsSpent = s.rules.AudioUploadCost
	if uploaded.UploadedAt.IsZero() {
		uploaded.UploadedAt = s.now()
	}

	score.SoundsUploaded++
	if err := s.scores.Save(ctx, score); err != nil {
		s.logger.Warn("failed to increment user sound upload counter", slog.Any("error", err))
	}

	if s.audit != nil {
		if err := s.audit.RecordUpload(ctx, uploaded); err != nil {
			s.logger.Warn("failed to record sound upload audit", slog.Any("error", err))
		}
	}

	if s.bus != nil {
		if err := s.bus.Publish(ctx, domain.Event{
			Type:       domain.EventSoundUploaded,
			GuildID:    req.GuildID,
			OccurredAt: uploaded.UploadedAt,
			Payload:    domain.SoundUploadedPayload{Sound: uploaded},
		}); err != nil {
			s.logger.Warn("failed to publish sound uploaded event", slog.Any("error", err))
		}
	}

	return uploaded, nil
}

func (s *Service) handleMessageCreated(ctx context.Context, ev domain.Event) error {
	p, ok := ev.Payload.(domain.MessageCreatedPayload)
	if !ok {
		return fmt.Errorf("invalid payload for %s: %w", ev.Type, domain.ErrInvalidInput)
	}
	if p.IsBot || p.GuildID == "" || p.AuthorID == "" {
		return nil
	}

	unlock := s.lockUser(p.GuildID, p.AuthorID)
	defer unlock()

	score, err := s.scores.GetOrCreate(ctx, p.GuildID, p.AuthorID)
	if err != nil {
		return fmt.Errorf("load score on message: %w", err)
	}

	now := s.now()
	if !score.LastMessageAt.IsZero() && now.Sub(score.LastMessageAt) < s.rules.MessageCooldown {
		return nil
	}

	awarded := score.AddPoints(s.rules.MessagePoints, s.rules.DailyCap, now)
	if awarded == 0 {
		return nil
	}
	score.LastMessageAt = now

	if err := s.scores.Save(ctx, score); err != nil {
		return fmt.Errorf("save score on message: %w", err)
	}
	return nil
}

func (s *Service) handleReactionAdded(ctx context.Context, ev domain.Event) error {
	p, ok := ev.Payload.(domain.ReactionAddedPayload)
	if !ok {
		return fmt.Errorf("invalid payload for %s: %w", ev.Type, domain.ErrInvalidInput)
	}
	// Ignorar bots y auto-reacciones para evitar farmeo de puntos.
	if p.IsBot || p.GuildID == "" || p.MessageAuthorID == "" || p.ReactorUserID == p.MessageAuthorID {
		return nil
	}

	unlock := s.lockUser(p.GuildID, p.MessageAuthorID)
	defer unlock()

	score, err := s.scores.GetOrCreate(ctx, p.GuildID, p.MessageAuthorID)
	if err != nil {
		return fmt.Errorf("load score on reaction: %w", err)
	}

	if awarded := score.AddPoints(s.rules.ReactionPoints, s.rules.DailyCap, s.now()); awarded == 0 {
		return nil
	}

	if err := s.scores.Save(ctx, score); err != nil {
		return fmt.Errorf("save score on reaction: %w", err)
	}
	return nil
}

func (s *Service) lockUser(guildID, userID string) func() {
	key := guildID + ":" + userID
	actual, _ := s.userLocks.LoadOrStore(key, &sync.Mutex{})
	mu := actual.(*sync.Mutex)
	mu.Lock()
	return mu.Unlock
}
