package bookingcomplete

import (
	"context"
	"log/slog"
	"time"
)

type BookingCompleteRepository interface {
	CompleteActiveBookings(ctx context.Context) (int64, error)
}

type BookingComplete struct {
	repo     BookingCompleteRepository
	interval time.Duration
}

func NewBookingCompleteWorker(
	repo BookingCompleteRepository,
	interval time.Duration,
) *BookingComplete {
	return &BookingComplete{
		repo:     repo,
		interval: interval,
	}
}

func (w *BookingComplete) Start(
	ctx context.Context,
	log *slog.Logger,
) {
	const op = "worker.BookingComplete"

	log = log.With(
		slog.String("operation", op),
	)

	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()

	log.Info("booking complete worker started")

	for {
		select {

		case <-ticker.C:

			count, err := w.repo.CompleteActiveBookings(ctx)

			if err != nil {
				log.Error(
					"complete active bookings failed",
					slog.String("error", err.Error()),
				)
				continue
			}

			if count > 0 {
				log.Info(
					"bookings completed",
					slog.Int64("count", count),
				)
			}

		case <-ctx.Done():

			log.Info("booking complete worker stopped")
			return
		}
	}
}
