package worker

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/antongolenev23/voltake-services/services/booking/internal/config"
	"github.com/antongolenev23/voltake-services/services/booking/internal/rabbitmq"
	"github.com/antongolenev23/voltake-services/services/booking/internal/repository/postgres"

	bookingcomplete "github.com/antongolenev23/voltake-services/services/booking/internal/worker/booking-complete"
	bookingexpire "github.com/antongolenev23/voltake-services/services/booking/internal/worker/booking-expire"
	bookingpublisher "github.com/antongolenev23/voltake-services/services/booking/internal/worker/booking-publisher"
)

type Worker struct {
	cfg *config.WorkerConfig
	log *slog.Logger

	db        *pgxpool.Pool
	publisher *rabbitmq.Publisher

	workers *Runner
}

func New(cfg *config.WorkerConfig, log *slog.Logger) *Worker {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	db, err := postgres.NewPgxpool(ctx, &cfg.Repository)
	if err != nil {
		log.Error("failed to initialize database", slog.String("error", err.Error()))
		os.Exit(1)
	}

	publisher, err := rabbitmq.NewPublisher(&cfg.RabbitMQ)
	if err != nil {
		log.Error("failed to connect rabbitmq", slog.String("error", err.Error()))
		os.Exit(1)
	}

	repo := postgres.New(db)

	expireWorker := bookingexpire.NewBookingExpireWorker(
		repo,
		cfg.Workers.BookingExpire.Interval,
		cfg.Workers.BookingExpire.Timeout,
	)

	completeWorker := bookingcomplete.NewBookingCompleteWorker(
		repo,
		cfg.Workers.BookingComplete.Interval,
	)

	outboxWorker := bookingpublisher.NewOutboxPublisher(
		repo,
		publisher,
		cfg.Workers.Outbox.Interval,
		cfg.Workers.Outbox.BatchSize,
	)

	runner := NewRunner(
		expireWorker,
		completeWorker,
		outboxWorker,
	)

	return &Worker{
		cfg:       cfg,
		log:       log,
		db:        db,
		publisher: publisher,
		workers:   runner,
	}
}

func (a *Worker) Run() {
	ctx, stop := signal.NotifyContext(
		context.Background(),
		syscall.SIGINT,
		syscall.SIGTERM,
	)
	defer stop()

	a.workers.Start(ctx, a.log)

	<-ctx.Done()

	a.log.Info("shutdown signal received")

	a.shutdown()
}

func (a *Worker) shutdown() {
	if err := a.publisher.Close(); err != nil {
		a.log.Warn(
			"failed to close rabbitmq publisher",
			slog.String("error", err.Error()),
		)
	} else {
		a.log.Info("rabbitmq connection closed gracefully")
	}

	a.db.Close()
	a.log.Info("database connection pool closed gracefully")
}
