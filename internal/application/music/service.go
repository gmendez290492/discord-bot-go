package music

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/gmendez290492/discord-bot-go/internal/domain"
	"github.com/gmendez290492/discord-bot-go/internal/ports"
)

// EnqueueInput contiene los parámetros de solicitud de reproducción.
type EnqueueInput struct {
	GuildID        string
	VoiceChannelID string
	RequestedBy    string
	Query          string
}

// EnqueueResult resume las pistas añadidas y el estado de reproducción resultante.
type EnqueueResult struct {
	TracksAdded     []domain.Track
	StartedPlayback bool
	NowPlaying      *domain.Track
}

// Service implementa los casos de uso del reproductor de música multi-fuente.
type Service struct {
	engine     ports.MusicEngine
	repo       ports.QueueRepository
	bus        ports.EventBus
	logger     *slog.Logger
	now        func() time.Time
	guildLocks sync.Map // key: guildID -> *sync.Mutex
}

// NewService crea una nueva instancia de music.Service.
func NewService(engine ports.MusicEngine, repo ports.QueueRepository, bus ports.EventBus, logger *slog.Logger) *Service {
	if logger == nil {
		logger = slog.Default()
	}
	return &Service{
		engine: engine,
		repo:   repo,
		bus:    bus,
		logger: logger,
		now:    time.Now,
	}
}

// Enqueue resuelve la URL o búsqueda, añade las pistas a la cola e inicia reproducción si está inactivo.
func (s *Service) Enqueue(ctx context.Context, in EnqueueInput) (EnqueueResult, error) {
	query := strings.TrimSpace(in.Query)
	if in.GuildID == "" || in.VoiceChannelID == "" || in.RequestedBy == "" || query == "" {
		return EnqueueResult{}, domain.ErrInvalidInput
	}

	tracks, err := s.engine.Resolve(ctx, query, in.RequestedBy)
	if err != nil {
		return EnqueueResult{}, fmt.Errorf("resolve tracks: %w", err)
	}
	if len(tracks) == 0 {
		return EnqueueResult{}, domain.ErrSourceUnavailable
	}

	unlock := s.lockGuild(in.GuildID)
	defer unlock()

	queue, err := s.getOrCreateQueue(ctx, in.GuildID, in.VoiceChannelID)
	if err != nil {
		return EnqueueResult{}, err
	}
	queue.VoiceChannelID = in.VoiceChannelID
	queue.Enqueue(tracks...)

	var started bool
	var nowPlaying *domain.Track
	if queue.State == domain.PlaybackIdle {
		next, ok := queue.PopNext()
		if ok {
			if err := s.engine.Play(ctx, in.GuildID, in.VoiceChannelID, *next); err != nil {
				return EnqueueResult{}, fmt.Errorf("start playback: %w", err)
			}
			started = true
			nowPlaying = next
		}
	}

	if err := s.repo.Save(ctx, queue); err != nil {
		return EnqueueResult{}, fmt.Errorf("save queue: %w", err)
	}

	if s.bus != nil {
		if pubErr := s.bus.Publish(ctx, domain.Event{
			Type:       domain.EventTrackRequested,
			GuildID:    in.GuildID,
			OccurredAt: s.now(),
			Payload: domain.TrackRequestedPayload{
				GuildID:        in.GuildID,
				VoiceChannelID: in.VoiceChannelID,
				RequestedBy:    in.RequestedBy,
				Query:          query,
				Source:         domain.DetectAudioSource(query),
				TracksAdded:    len(tracks),
			},
		}); pubErr != nil {
			s.logger.Warn("failed to publish track requested event", slog.Any("error", pubErr))
		}
	}

	return EnqueueResult{
		TracksAdded:     tracks,
		StartedPlayback: started,
		NowPlaying:      nowPlaying,
	}, nil
}

// Skip salta a la siguiente pista de la cola o detiene el reproductor si no hay más pistas.
func (s *Service) Skip(ctx context.Context, guildID string) (*domain.Track, error) {
	if guildID == "" {
		return nil, domain.ErrInvalidInput
	}
	unlock := s.lockGuild(guildID)
	defer unlock()

	queue, err := s.repo.Get(ctx, guildID)
	if err != nil {
		return nil, fmt.Errorf("load queue: %w", err)
	}
	if queue.Current == nil && len(queue.Upcoming) == 0 {
		return nil, domain.ErrEmptyQueue
	}

	next, ok := queue.PopNext()
	if !ok {
		if err := s.engine.Stop(ctx, guildID); err != nil {
			return nil, fmt.Errorf("stop playback after queue end: %w", err)
		}
		if err := s.repo.Save(ctx, queue); err != nil {
			return nil, fmt.Errorf("save empty queue: %w", err)
		}
		return nil, nil
	}

	if err := s.engine.Play(ctx, guildID, queue.VoiceChannelID, *next); err != nil {
		return nil, fmt.Errorf("play next track: %w", err)
	}
	if err := s.repo.Save(ctx, queue); err != nil {
		return nil, fmt.Errorf("save queue after skip: %w", err)
	}
	return next, nil
}

// OnTrackEnded avanza la cola automáticamente cuando Lavalink notifica fin de pista.
func (s *Service) OnTrackEnded(ctx context.Context, guildID string) (*domain.Track, error) {
	return s.Skip(ctx, guildID)
}

// Pause pausa la reproducción activa.
func (s *Service) Pause(ctx context.Context, guildID string) error {
	return s.setPaused(ctx, guildID, true)
}

// Resume reanuda la reproducción pausada.
func (s *Service) Resume(ctx context.Context, guildID string) error {
	return s.setPaused(ctx, guildID, false)
}

func (s *Service) setPaused(ctx context.Context, guildID string, paused bool) error {
	if guildID == "" {
		return domain.ErrInvalidInput
	}
	unlock := s.lockGuild(guildID)
	defer unlock()

	queue, err := s.repo.Get(ctx, guildID)
	if err != nil {
		return fmt.Errorf("load queue: %w", err)
	}
	if queue.Current == nil {
		return domain.ErrEmptyQueue
	}

	if err := s.engine.Pause(ctx, guildID, paused); err != nil {
		return fmt.Errorf("set pause=%t: %w", paused, err)
	}
	if paused {
		queue.State = domain.PlaybackPaused
	} else {
		queue.State = domain.PlaybackPlaying
	}

	if err := s.repo.Save(ctx, queue); err != nil {
		return fmt.Errorf("save queue pause state: %w", err)
	}
	return nil
}

// Stop detiene la reproducción y limpia la cola del servidor.
func (s *Service) Stop(ctx context.Context, guildID string) error {
	if guildID == "" {
		return domain.ErrInvalidInput
	}
	unlock := s.lockGuild(guildID)
	defer unlock()

	queue, err := s.repo.Get(ctx, guildID)
	if errors.Is(err, domain.ErrNotFound) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("load queue for stop: %w", err)
	}

	if err := s.engine.Stop(ctx, guildID); err != nil {
		return fmt.Errorf("stop engine: %w", err)
	}
	queue.Clear()

	if err := s.repo.Save(ctx, queue); err != nil {
		return fmt.Errorf("save cleared queue: %w", err)
	}
	return nil
}

// SetVolume ajusta el volumen de reproducción dentro de [0, 100].
func (s *Service) SetVolume(ctx context.Context, guildID string, volume int) error {
	if guildID == "" {
		return domain.ErrInvalidInput
	}
	unlock := s.lockGuild(guildID)
	defer unlock()

	queue, err := s.getOrCreateQueue(ctx, guildID, "")
	if err != nil {
		return err
	}
	if err := queue.SetVolume(volume); err != nil {
		return err
	}
	if err := s.engine.SetVolume(ctx, guildID, volume); err != nil {
		return fmt.Errorf("set engine volume: %w", err)
	}
	if err := s.repo.Save(ctx, queue); err != nil {
		return fmt.Errorf("save queue volume: %w", err)
	}
	return nil
}

// GetQueue devuelve una copia inmutable del estado actual de la cola.
func (s *Service) GetQueue(ctx context.Context, guildID string) (*domain.GuildQueue, error) {
	if guildID == "" {
		return nil, domain.ErrInvalidInput
	}
	q, err := s.repo.Get(ctx, guildID)
	if err != nil {
		return nil, fmt.Errorf("get queue: %w", err)
	}
	return q.Clone(), nil
}

func (s *Service) getOrCreateQueue(ctx context.Context, guildID, voiceChannelID string) (*domain.GuildQueue, error) {
	q, err := s.repo.Get(ctx, guildID)
	if errors.Is(err, domain.ErrNotFound) {
		return domain.NewGuildQueue(guildID, voiceChannelID)
	}
	if err != nil {
		return nil, fmt.Errorf("load guild queue: %w", err)
	}
	return q, nil
}

func (s *Service) lockGuild(guildID string) func() {
	actual, _ := s.guildLocks.LoadOrStore(guildID, &sync.Mutex{})
	mu := actual.(*sync.Mutex)
	mu.Lock()
	return mu.Unlock
}
