package bookingexpire

import (
	"context"
	"log/slog"
	"time"
)

type BookingExpireRepository interface {
	ExpireUnclaimedBookings(ctx context.Context, timeout time.Duration) (int64, error)
}

type BookingExpire struct {
	repo     BookingExpireRepository
	interval time.Duration
	timeout  time.Duration
}

func NewBookingExpireWorker(
	repo BookingExpireRepository,
	interval time.Duration,
	timeout time.Duration,
) *BookingExpire {
	return &BookingExpire{
		repo:     repo,
		interval: interval,
		timeout:  timeout,
	}
}

func (w *BookingExpire) Start(
	ctx context.Context,
	log *slog.Logger,
) {
	const op = "worker.BookingExpire"

	log = log.With(
		slog.String("operation", op),
	)

	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()

	log.Info("booking expire worker started")

	for {
		select {

		case <-ticker.C:

			count, err := w.repo.ExpireUnclaimedBookings(
				ctx,
				w.timeout,
			)

			if err != nil {
				log.Error(
					"expire unclaimed bookings failed",
					slog.String("error", err.Error()),
				)
				continue
			}

			if count > 0 {
				log.Info(
					"bookings expired",
					slog.Int64("count", count),
				)
			}

		case <-ctx.Done():

			log.Info("booking expire worker stopped")
			return
		}
	}
}
