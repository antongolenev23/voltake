package handler

import (
	"context"
	"encoding/json"
	"log/slog"

	"github.com/rabbitmq/amqp091-go"

	"github.com/antongolenev23/voltake-services/services/notification/internal/domain"
	"github.com/antongolenev23/voltake-services/services/notification/internal/email"
)

type BookingHandler struct {
	emailer *email.Sender
	log     *slog.Logger // do not set logger!!!
}

func NewBookingHandler(
	emailer *email.Sender,
	log *slog.Logger,
) *BookingHandler {

	return &BookingHandler{
		emailer: emailer,
		log:     log,
	}
}

func (h *BookingHandler) Handle(
	ctx context.Context,
	msg amqp091.Delivery,
) error {

	switch msg.RoutingKey {

	case "booking.created":

		var payload domain.BookingCreatedPayload

		if err := json.Unmarshal(msg.Body, &payload); err != nil {
			return err
		}

		return h.emailer.SendBookingCreated(
			ctx,
			payload,
		)

	default:

		h.log.Warn(
			"unknown event",
			"type",
			msg.RoutingKey,
		)

		return nil
	}
}
