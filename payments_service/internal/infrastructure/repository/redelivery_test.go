package repository

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"wishmarket/messaging"
	"wishmarket/messaging/outbox"
	"wishmarket/messaging/rabbitmq"
	"wishmarket/payments_service/internal/application"
	"wishmarket/payments_service/internal/transport/events"
)

func TestBrokerRedeliveryAfterCommit(t *testing.T) {
	url := os.Getenv("TEST_AMQP_URL")
	if url == "" {
		t.Skip("run scripts/redelivery.sh to test with an isolated RabbitMQ")
	}

	ctx, cancel := context.WithTimeout(t.Context(), 45*time.Second)
	var workers sync.WaitGroup
	defer workers.Wait()
	defer cancel()

	source := openRepository(t, filepath.Join(t.TempDir(), "source.db"))
	target := openRepository(t, filepath.Join(t.TempDir(), "payments.db"))
	if err := target.Create(ctx, "alice"); err != nil {
		t.Fatal(err)
	}
	if _, err := target.Credit(ctx, "alice", 100); err != nil {
		t.Fatal(err)
	}

	tx, err := source.db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	request := messaging.PaymentRequest{OrderID: "a", UserID: "alice", Amount: 40}
	if err := outbox.Enqueue(ctx, tx, "original", request); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}

	handler := events.NewHandler(application.NewService(target))
	received := make(chan string, 2)
	first := true
	consumer := rabbitmq.Consumer(func(ctx context.Context, id string, body []byte) error {
		if err := handler(ctx, id, body); err != nil {
			return err
		}
		select {
		case received <- id:
		case <-ctx.Done():
			return ctx.Err()
		}
		if first {
			first = false
			return errors.New("simulated disconnect after commit, before ACK")
		}
		return nil
	})

	queue := "test." + uuid.NewString()
	workers.Go(func() { rabbitmq.Run(ctx, url, queue, consumer) })
	workers.Go(func() { rabbitmq.Run(ctx, url, queue, rabbitmq.Publisher(source.Outbox())) })
	for i := range 2 {
		select {
		case id := <-received:
			if id != "original" {
				t.Fatalf("unexpected message ID: %s", id)
			}
		case <-ctx.Done():
			t.Fatalf("missing delivery %d: %v", i+1, ctx.Err())
		}
	}

	checkBalance(t, target, 60)
	checkResult(t, target, "")
}
