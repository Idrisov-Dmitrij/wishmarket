package rabbitmq

import (
	"context"
	"errors"
	"log/slog"

	amqp "github.com/rabbitmq/amqp091-go"
)

type Handler func(ctx context.Context, messageID string, body []byte) error

func Consumer(handle Handler) Worker {
	return func(ctx context.Context, channel *amqp.Channel, queue string) error {
		if err := channel.Qos(1, 0, false); err != nil {
			return err
		}
		deliveries, err := channel.Consume(queue, "", false, false, false, false, nil)
		if err != nil {
			return err
		}

		for {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case delivery, ok := <-deliveries:
				if !ok {
					return amqp.ErrClosed
				}
				err := handle(ctx, delivery.MessageId, delivery.Body)
				if errors.Is(err, ErrInvalidMessage) {
					slog.Warn("rejecting message", "queue", queue, "id", delivery.MessageId)
					err = delivery.Reject(false)
				} else if err == nil {
					err = delivery.Ack(false)
				}
				if err != nil {
					return err
				}
			}
		}
	}
}
