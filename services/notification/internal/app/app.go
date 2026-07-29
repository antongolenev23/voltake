package app

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/antongolenev23/voltake-services/services/notification/internal/config"
	"github.com/antongolenev23/voltake-services/services/notification/internal/email"
	"github.com/antongolenev23/voltake-services/services/notification/internal/handler"
	"github.com/antongolenev23/voltake-services/services/notification/internal/rabbitmq"
)

type App struct {
	cfg *config.Config
	log *slog.Logger

	consumer *rabbitmq.Consumer
	handler  *handler.BookingHandler
}

func New(
	cfg *config.Config,
	log *slog.Logger,
) *App {

	consumer, err := rabbitmq.NewConsumer(&cfg.RabbitMQ, log)
	if err != nil {
		log.Error(
			"failed to init rabbitmq consumer",
			"error",
			err,
		)
		os.Exit(1)
	}

	emailer, err := email.NewSender(&cfg.Email)
	if err != nil {
		log.Error(
			"failed to init email sender",
			"error",
			err,
		)
		os.Exit(1)
	}

	bookingHandler := handler.NewBookingHandler(
		emailer,
		log,
	)

	return &App{
		cfg:      cfg,
		log:      log,
		consumer: consumer,
		handler:  bookingHandler,
	}
}

func (a *App) Run() {

	ctx, stop := signal.NotifyContext(
		context.Background(),
		syscall.SIGINT,
		syscall.SIGTERM,
	)

	defer stop()

	go func() {

		a.log.Info(
			"starting rabbitmq consumer",
		)

		if err := a.consumer.Consume(
			ctx,
			a.handler.Handle,
		); err != nil {

			a.log.Error(
				"consumer stopped",
				"error",
				err,
			)

			os.Exit(1)

			// add reconnect
		}

	}()

	<-ctx.Done()

	a.log.Info("shutdown signal received")

	shutdownCtx, cancel := context.WithTimeout(
		context.Background(),
		15*time.Second,
	)

	defer cancel()

	a.shutdown(shutdownCtx)
}

func (a *App) shutdown(ctx context.Context) {

	if err := a.consumer.Close(); err != nil {

		a.log.Warn(
			"failed to close rabbitmq",
			"error",
			err,
		)

	} else {

		a.log.Info(
			"rabbitmq connection closed gracefully",
		)
	}

	a.log.Info(
		"notification service stopped",
	)
}
