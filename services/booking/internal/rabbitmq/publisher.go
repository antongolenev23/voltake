package rabbitmq

import (
	"context"
	"fmt"

	"github.com/rabbitmq/amqp091-go"

	"github.com/antongolenev23/voltake-services/services/booking/internal/config"
	"github.com/antongolenev23/voltake-services/services/booking/internal/outbox"
)

type Publisher struct {
	conn    *amqp091.Connection
	channel *amqp091.Channel
}

func NewPublisher(
	cfg *config.ConfigRabbitMQ,
) (*Publisher, error) {
	const op = "rabbitmq.NewPublisher"

	url := fmt.Sprintf(
		"amqp://%s:%s@%s:%d/",
		cfg.User,
		cfg.Password,
		cfg.Host,
		cfg.Port,
	)

	conn, err := amqp091.Dial(url)
	if err != nil {
		return nil, fmt.Errorf("%s: connect: %w", op, err)
	}

	channel, err := conn.Channel()
	if err != nil {
		conn.Close()

		return nil, fmt.Errorf("%s: create channel: %w", op, err)
	}

	err = channel.ExchangeDeclare(
		"booking.events",
		"topic",
		true,
		false,
		false,
		false,
		nil,
	)

	if err != nil {
		channel.Close()
		conn.Close()

		return nil, fmt.Errorf("%s: declare exchange: %w", op, err)
	}

	return &Publisher{
		conn:    conn,
		channel: channel,
	}, nil
}

func (p *Publisher) Publish(
	ctx context.Context,
	event outbox.Event,
) error {
	const op = "rabbitmq.Publish"

	err := p.channel.PublishWithContext(
		ctx,
		"booking.events",
		event.EventType,
		false,
		false,
		amqp091.Publishing{
			Headers: amqp091.Table{
				"request_id": event.RequestID.String(),
			},
			ContentType:  "application/json",
			Body:         event.Payload,
			MessageId:    event.ID.String(),
			DeliveryMode: amqp091.Persistent,
		},
	)

	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (p *Publisher) Close() error {
	if err := p.channel.Close(); err != nil {
		return err
	}

	return p.conn.Close()
}
