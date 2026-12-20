package repository

import (
	"encoding/json"
	"errors"
	"path/filepath"
	"testing"

	"wishmarket/messaging"
	"wishmarket/orders_service/internal/application"
	"wishmarket/orders_service/internal/domain"
)

func TestOrderAndOutbox(t *testing.T) {
	ctx := t.Context()
	r, err := NewSQLiteRepository(ctx, filepath.Join(t.TempDir(), "orders.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	service := application.NewService(r)
	_, err = r.db.Exec(`CREATE TRIGGER fail BEFORE INSERT ON outbox
        BEGIN SELECT RAISE(ABORT,'test failure'); END`)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.CreateOrder(ctx, "alice", 42, "book"); err == nil {
		t.Fatal("expected outbox failure")
	}
	if list, err := service.ListOrders(ctx, "alice"); err != nil || len(list) != 0 {
		t.Fatalf("partial order: %+v %v", list, err)
	}
	if _, err := r.db.Exec("DROP TRIGGER fail"); err != nil {
		t.Fatal(err)
	}
	order, err := service.CreateOrder(ctx, "alice", 42, "book")
	if err != nil || order.Status != domain.New {
		t.Fatalf("order: %+v %v", order, err)
	}
	msg, err := r.Outbox().Next(ctx)
	if err != nil || msg == nil {
		t.Fatalf("missing request: %v", err)
	}
	var request messaging.PaymentRequest
	if err := json.Unmarshal(msg.Body, &request); err != nil || request.OrderID != order.ID || request.UserID != "alice" || request.Amount != 42 {
		t.Fatalf("request: %+v %v", request, err)
	}
	if _, err := service.GetOrder(ctx, "bob", order.ID); !errors.Is(err, domain.ErrOrderNotFound) {
		t.Fatalf("other user's order: %v", err)
	}
	for _, success := range []bool{true, true, false} {
		if err := service.ApplyPayment(ctx, order.ID, success, "INSUFFICIENT_FUNDS"); err != nil {
			t.Fatal(err)
		}
	}
	saved, err := service.GetOrder(ctx, "alice", order.ID)
	if err != nil || saved.Status != domain.Finished || saved.Reason != "" {
		t.Fatalf("terminal state changed: %+v %v", saved, err)
	}
}
