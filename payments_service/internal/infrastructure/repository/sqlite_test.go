package repository

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"path/filepath"
	"sync"
	"testing"

	"wishmarket/messaging"
	"wishmarket/payments_service/internal/application"
	"wishmarket/payments_service/internal/domain"
	"wishmarket/payments_service/internal/transport/events"
)

func openRepository(t *testing.T, path string) *SQLiteRepository {
	t.Helper()
	r, err := NewSQLiteRepository(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { r.Close() })
	return r
}

func checkBalance(t *testing.T, r *SQLiteRepository, want int64) {
	t.Helper()
	account, err := r.Get(t.Context(), "alice")
	if err != nil || account.Balance != want {
		t.Fatalf("account = %+v, err = %v, want %d", account, err, want)
	}
}

func TestConcurrentOperations(t *testing.T) {
	ctx := t.Context()
	path := filepath.Join(t.TempDir(), "payments.db")
	repos := []*SQLiteRepository{openRepository(t, path), openRepository(t, path)}
	r := repos[0]
	if err := r.Create(ctx, "alice"); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Credit(ctx, "alice", 1000); err != nil {
		t.Fatal(err)
	}

	var group sync.WaitGroup
	for i := range 40 {
		repo := repos[i%2]
		group.Go(func() {
			if _, err := repo.Credit(ctx, "alice", 3); err != nil {
				t.Error(err)
			}
		})
		group.Go(func() {
			payment := domain.Payment{
				OrderID:   fmt.Sprintf("order-%d", i%10),
				MessageID: fmt.Sprintf("message-%d", i%20),
				UserID:    "alice",
				Amount:    50,
			}
			if err := repo.ProcessOnce(ctx, payment); err != nil {
				t.Error(err)
			}
		})
	}
	group.Wait()
	checkBalance(t, r, 1000+40*3-10*50)
	for _, table := range []string{"inbox", "outbox"} {
		var count int
		if err := r.db.QueryRow("SELECT COUNT(*) FROM " + table).Scan(&count); err != nil || count != 10 {
			t.Fatalf("%s rows = %d, err = %v", table, count, err)
		}
	}
}

func TestPaymentRollbackAndRedelivery(t *testing.T) {
	ctx := t.Context()
	path := filepath.Join(t.TempDir(), "payments.db")
	r := openRepository(t, path)
	if err := r.Create(ctx, "alice"); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Credit(ctx, "alice", 100); err != nil {
		t.Fatal(err)
	}

	_, err := r.db.Exec(`CREATE TRIGGER fail BEFORE INSERT ON outbox
        BEGIN SELECT RAISE(ABORT,'test failure'); END`)
	if err != nil {
		t.Fatal(err)
	}
	handler := events.NewHandler(application.NewService(r))
	body := []byte(`{"user_id":"alice","order_id":"a","amount":99}`)
	if err := handler(ctx, "m", body); err == nil {
		t.Fatal("expected failure writing the result")
	}
	checkBalance(t, r, 100)
	if _, err := r.db.Exec("DROP TRIGGER fail"); err != nil {
		t.Fatal(err)
	}
	if err := handler(ctx, "m", body); err != nil {
		t.Fatal(err)
	}
	r.Close()
	r = openRepository(t, path)
	handler = events.NewHandler(application.NewService(r))
	if err := handler(ctx, "m", body); err != nil {
		t.Fatal(err)
	}
	checkBalance(t, r, 1)
	checkResult(t, r, "")
}

func checkResult(t *testing.T, r *SQLiteRepository, reason string) {
	t.Helper()
	ctx := t.Context()
	store := r.Outbox()
	msg, err := store.Next(ctx)
	if err != nil || msg == nil {
		t.Fatalf("missing event: %v", err)
	}
	var result messaging.PaymentResult
	if err := json.Unmarshal(msg.Body, &result); err != nil || result.OrderID != "a" || result.Reason != reason || result.Success != (reason == "") {
		t.Fatalf("result = %+v, err = %v", result, err)
	}
	if err := store.MarkSent(ctx, msg.ID); err != nil {
		t.Fatal(err)
	}
	if next, err := store.Next(ctx); err != nil || next != nil {
		t.Fatalf("unexpected pending event: %v, %v", next, err)
	}
}

func TestFailureIsFinal(t *testing.T) {
	for _, reason := range []string{domain.AccountMissing, domain.InsufficientFunds} {
		t.Run(reason, func(t *testing.T) {
			ctx := t.Context()
			r := openRepository(t, filepath.Join(t.TempDir(), "payments.db"))
			if reason == domain.InsufficientFunds {
				if err := r.Create(ctx, "alice"); err != nil {
					t.Fatal(err)
				}
			}
			payment := domain.Payment{MessageID: "m", OrderID: "a", UserID: "alice", Amount: 10}
			if err := r.ProcessOnce(ctx, payment); err != nil {
				t.Fatal(err)
			}
			if reason == domain.AccountMissing {
				if err := r.Create(ctx, "alice"); err != nil {
					t.Fatal(err)
				}
			}
			if _, err := r.Credit(ctx, "alice", 20); err != nil {
				t.Fatal(err)
			}
			payment.MessageID = "retry"
			if err := r.ProcessOnce(ctx, payment); err != nil {
				t.Fatal(err)
			}
			checkBalance(t, r, 20)
			checkResult(t, r, reason)
		})
	}
}

func TestOverflowAndInvalidCredit(t *testing.T) {
	ctx := t.Context()
	r := openRepository(t, filepath.Join(t.TempDir(), "payments.db"))
	service := application.NewService(r)
	if _, err := service.CreateAccount(ctx, "alice"); err != nil {
		t.Fatal(err)
	}
	if _, err := service.TopUp(ctx, "alice", math.MaxInt64); err != nil {
		t.Fatal(err)
	}
	if _, err := service.TopUp(ctx, "alice", 1); !errors.Is(err, domain.ErrBalanceOverflow) {
		t.Fatalf("overflow: %v", err)
	}
	if _, err := service.TopUp(ctx, "alice", -1); !errors.Is(err, domain.ErrInvalidAmount) {
		t.Fatalf("negative amount: %v", err)
	}
	checkBalance(t, r, math.MaxInt64)
}
