package worker

import (
	"context"
	"log/slog"

	bookingcomplete "github.com/antongolenev23/voltake-services/services/booking/internal/worker/booking-complete"
	bookingexpire "github.com/antongolenev23/voltake-services/services/booking/internal/worker/booking-expire"
	bookingpublisher "github.com/antongolenev23/voltake-services/services/booking/internal/worker/booking-publisher"
)

type Runner struct {
	expire   *bookingexpire.BookingExpire
	complete *bookingcomplete.BookingComplete
	outbox   *bookingpublisher.OutboxPublisher
}

func NewRunner(
	expire *bookingexpire.BookingExpire,
	complete *bookingcomplete.BookingComplete,
	outbox *bookingpublisher.OutboxPublisher,
) *Runner {
	return &Runner{
		expire:   expire,
		complete: complete,
		outbox:   outbox,
	}
}

func (w *Runner) Start(
	ctx context.Context,
	log *slog.Logger,
) {
	go w.expire.Start(ctx, log)
	go w.complete.Start(ctx, log)
	go w.outbox.Start(ctx, log)

	log.Info("booking workers started")

	<-ctx.Done()

	log.Info("booking workers stopped")
}
