package rabbitmq

import (
	"context"
	"errors"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"

	"wishmarket/messaging/outbox"
)

type Outbox interface {
	Next(ctx context.Context) (*outbox.Message, error)
	MarkSent(ctx context.Context, id string) error
}

func Publisher(store Outbox) Worker {
	return func(ctx context.Context, channel *amqp.Channel, queue string) error {
		if err := channel.Confirm(false); err != nil {
			return err
		}

		confirms := channel.NotifyPublish(make(chan amqp.Confirmation, 1))
		returns := channel.NotifyReturn(make(chan amqp.Return, 1))
		closed := channel.NotifyClose(make(chan *amqp.Error, 1))

		for ctx.Err() == nil {
			message, err := store.Next(ctx)
			if err != nil {
				return err
			}
			if message == nil {
				select {
				case <-ctx.Done():
					return ctx.Err()
				case <-closed:
					return amqp.ErrClosed
				case <-time.After(150 * time.Millisecond):
					continue
				}
			}

			err = channel.PublishWithContext(ctx, "", queue, true, false, amqp.Publishing{
				MessageId:    message.ID,
				ContentType:  "application/json",
				DeliveryMode: amqp.Persistent,
				Body:         message.Body,
			})
			if err != nil {
				return err
			}

			if err := awaitConfirm(ctx, confirms, returns); err != nil {
				return err
			}
			if err := store.MarkSent(ctx, message.ID); err != nil {
				return err
			}
		}
		return ctx.Err()
	}
}

func awaitConfirm(ctx context.Context, confirms <-chan amqp.Confirmation, returns <-chan amqp.Return) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(10 * time.Second):
		return errors.New("publisher confirm timeout")
	case confirmation, ok := <-confirms:
		if !ok || !confirmation.Ack {
			return errors.New("publish not confirmed")
		}
		select {
		case <-returns:
			return errors.New("message returned by broker")
		default:
			return nil
		}
	}
}
