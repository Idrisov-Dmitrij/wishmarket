package rabbitmq

import (
	"context"
	"errors"
	"log/slog"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

var ErrInvalidMessage = errors.New("invalid message")

type Worker func(ctx context.Context, channel *amqp.Channel, queue string) error

func Run(ctx context.Context, url string, queue string, worker Worker) {
	backoff := time.Second
	for ctx.Err() == nil {
		started := time.Now()
		err := runSession(ctx, url, queue, worker)
		if ctx.Err() != nil {
			return
		}
		if time.Since(started) > 30*time.Second {
			backoff = time.Second
		}
		slog.Warn("rabbitmq session failed", "queue", queue, "error", err, "retry", backoff)
		select {
		case <-ctx.Done():
			return
		case <-time.After(backoff):
			backoff = min(10*time.Second, 2*backoff)
		}
	}
}

func runSession(ctx context.Context, url string, queue string, worker Worker) error {
	conn, err := amqp.DialConfig(url, amqp.Config{
		Dial:      amqp.DefaultDial(5 * time.Second),
		Heartbeat: 5 * time.Second,
	})
	if err != nil {
		return err
	}
	defer conn.Close()

	channel, err := conn.Channel()
	if err != nil {
		return err
	}

	dead := queue + ".dead"
	if _, err := channel.QueueDeclare(dead, true, false, false, false, nil); err != nil {
		return err
	}
	_, err = channel.QueueDeclare(queue, true, false, false, false, amqp.Table{
		"x-dead-letter-exchange":    "",
		"x-dead-letter-routing-key": dead,
	})
	if err != nil {
		return err
	}

	slog.Info("rabbitmq connected", "queue", queue)
	return worker(ctx, channel, queue)
}
