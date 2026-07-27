package outboxpublisher

import (
	"context"
	"log/slog"
	"time"

	"github.com/google/uuid"

	"github.com/antongolenev23/voltake-services/services/booking/internal/outbox"
)

type OutboxRepository interface {
	GetPendingEvents(ctx context.Context, limit int) ([]outbox.Event, error)
	MarkProcessed(ctx context.Context, id uuid.UUID) error
}

type Publisher interface {
	Publish(ctx context.Context, event outbox.Event) error
}

type OutboxPublisher struct {
	repo      OutboxRepository
	publisher Publisher
	interval  time.Duration
	batchSize int
}

func NewOutboxPublisher(
	repo OutboxRepository,
	publisher Publisher,
	interval time.Duration,
	batchSize int,
) *OutboxPublisher {
	return &OutboxPublisher{
		repo:      repo,
		publisher: publisher,
		interval:  interval,
		batchSize: batchSize,
	}
}

func (w *OutboxPublisher) Start(
	ctx context.Context,
	log *slog.Logger,
) {
	const op = "worker.OutboxPublisher"

	log = log.With(
		slog.String("operation", op),
	)

	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()

	log.Info("outbox publisher worker started")

	for {
		select {

		case <-ticker.C:

			events, err := w.repo.GetPendingEvents(ctx, w.batchSize)
			if err != nil {
				log.Error("failed to get pending events", slog.String("error", err.Error()))
				continue
			}

			for _, event := range events {

				if err := w.publisher.Publish(ctx, event); err != nil {
					log.Error("failed to publish event",
						slog.String("event_id", event.ID.String()),
						slog.String("error", err.Error()),
					)
					continue
				}

				if err := w.repo.MarkProcessed(ctx, event.ID); err != nil {
					log.Error(
						"failed to mark event as processed",
						slog.String("event_id", event.ID.String()),
						slog.String("error", err.Error()),
					)
				}
			}

			if len(events) > 0 {
				log.Info(
					"outbox events published",
					slog.Int("count", len(events)),
				)
			}

		case <-ctx.Done():

			log.Info("outbox publisher worker stopped")

			return
		}
	}
}
