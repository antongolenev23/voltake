package rabbitmq

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/rabbitmq/amqp091-go"

	"github.com/antongolenev23/voltake-services/pkg/concurrency/semaphore"
	"github.com/antongolenev23/voltake-services/pkg/logger"
	"github.com/antongolenev23/voltake-services/pkg/rabbitmq/message"
	"github.com/antongolenev23/voltake-services/pkg/types"
	"github.com/antongolenev23/voltake-services/services/notification/internal/config"
)

type Consumer struct {
	url string

	conn    *amqp091.Connection
	channel *amqp091.Channel

	queue string

	wg  sync.WaitGroup
	sem *semaphore.Semaphore

	log *slog.Logger
}

func NewConsumer(
	cfg *config.ConfigRabbitMQ,
	log *slog.Logger,
) (*Consumer, error) {

	url := fmt.Sprintf(
		"amqp://%s:%s@%s:%d/",
		cfg.User,
		cfg.Password,
		cfg.Host,
		cfg.Port,
	)

	return &Consumer{
		url:   url,
		queue: cfg.Queue,
		sem:   semaphore.New(100),
		log:   log,
	}, nil
}

func (c *Consumer) connect() error {

	c.log.Info(
		"connecting to rabbitmq",
	)

	conn, err := amqp091.Dial(c.url)

	if err != nil {

		c.log.Error(
			"rabbitmq connection failed",
			slog.String("error", err.Error()),
		)

		return err
	}

	channel, err := conn.Channel()

	if err != nil {

		conn.Close()

		c.log.Error(
			"rabbitmq channel creation failed",
			slog.String("error", err.Error()),
		)

		return err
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

		c.log.Error(
			"exchange declare failed",
			slog.String("error", err.Error()),
		)

		return err
	}

	queue, err := channel.QueueDeclare(
		c.queue,
		true,
		false,
		false,
		false,
		nil,
	)

	if err != nil {

		channel.Close()
		conn.Close()

		c.log.Error(
			"queue declare failed",
			slog.String("error", err.Error()),
		)

		return err
	}

	err = channel.QueueBind(
		queue.Name,
		"booking.*",
		"booking.events",
		false,
		nil,
	)

	if err != nil {

		channel.Close()
		conn.Close()

		c.log.Error(
			"queue bind failed",
			slog.String("error", err.Error()),
		)

		return err
	}

	err = channel.Qos(
		20,
		0,
		false,
	)

	if err != nil {

		channel.Close()
		conn.Close()

		c.log.Error(
			"qos setup failed",
			slog.String("error", err.Error()),
		)

		return err
	}

	c.conn = conn
	c.channel = channel

	c.log.Info(
		"connected to rabbitmq",
		slog.String("queue", c.queue),
	)

	return nil
}

type Handler func(
	ctx context.Context,
	log *slog.Logger,
	msg amqp091.Delivery,
) error

func (c *Consumer) Consume(
	ctx context.Context,
	handler Handler,
) error {

	delay := time.Second

	for {

		err := c.consumeOnce(
			ctx,
			handler,
		)

		if err != nil {

			c.log.Error(
				"consumer stopped, retrying",
				slog.String("error", err.Error()),
				slog.Duration("retry_after", delay),
			)
		}

		c.closeConnection()

		select {

		case <-ctx.Done():

			c.log.Info(
				"consumer shutdown requested",
			)

			return nil

		case <-time.After(delay):

			c.log.Info(
				"restarting consumer",
			)
		}

		if delay < time.Minute {
			delay *= 2
		}
	}
}

func (c *Consumer) consumeOnce(
	ctx context.Context,
	handler Handler,
) error {
	if err := c.connect(); err != nil {

		return fmt.Errorf(
			"connect error: %w",
			err,
		)
	}

	msgs, err := c.channel.Consume(
		c.queue,
		"",
		false,
		false,
		false,
		false,
		nil,
	)

	if err != nil {

		return fmt.Errorf(
			"consume: %w",
			err,
		)
	}

	c.log.Info(
		"consumer started",
		"queue",
		c.queue,
	)

	for {

		select {

		case msg, ok := <-msgs:

			if !ok {

				return fmt.Errorf(
					"delivery channel closed",
				)
			}

			msgCtx := ctx

			requestID, err := message.GetRequestID(msg)
			if err != nil {
				c.log.Error("failed to get request id", "error", err)
			} else {
				msgCtx = context.WithValue(
					msgCtx,
					types.RequestIDKey,
					requestID,
				)
			}

			msgLog := logger.WithRequestContext(msgCtx, c.log, "rabbitmq.Consumer")

			if err := c.sem.Acquire(msgCtx); err != nil {

				return fmt.Errorf(
					"semaphore acquire: %w",
					err,
				)
			}

			c.wg.Add(1)

			go func(ctx context.Context, msg amqp091.Delivery) {

				defer func() {

					c.sem.Release()
					c.wg.Done()

				}()

				err := handler(msgCtx, msgLog, msg)

				if err != nil {

					msgLog.Error(
						"message processing failed",
						"error",
						err,
					)

					if nackErr := msg.Nack(
						false,
						true,
					); nackErr != nil {

						msgLog.Error(
							"message nack failed",
							"error",
							nackErr,
						)
					}

					return
				}

				if err := msg.Ack(false); err != nil {

					msgLog.Error(
						"message ack failed",
						"error",
						err,
					)

				}

				msgLog.Info("message sent into SMTP server")

			}(msgCtx, msg)

		case <-ctx.Done():

			return nil
		}
	}
}

func (c *Consumer) closeConnection() {

	if c.channel != nil {

		if err := c.channel.Close(); err != nil {

			c.log.Error(
				"rabbitmq channel close failed",
				"error",
				err,
			)
		}

		c.channel = nil
	}

	if c.conn != nil {

		if err := c.conn.Close(); err != nil {

			c.log.Error(
				"rabbitmq connection close failed",
				"error",
				err,
			)
		}

		c.conn = nil
	}
}

func (c *Consumer) Close() error {

	c.log.Info(
		"waiting for active handlers",
	)

	c.wg.Wait()

	c.closeConnection()

	c.log.Info(
		"consumer closed",
	)

	return nil
}
