package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/google/uuid"

	"wishmarket/messaging"
	"wishmarket/messaging/outbox"
	"wishmarket/orders_service/internal/domain"
)

const schema = `
    CREATE TABLE IF NOT EXISTS orders (
        id TEXT PRIMARY KEY NOT NULL,
        user_id TEXT NOT NULL,
        amount INTEGER NOT NULL CHECK (amount>0),
        description TEXT NOT NULL,
        status TEXT NOT NULL CHECK(status IN ('NEW','FINISHED','CANCELLED')),
        reason TEXT NOT NULL DEFAULT '',
        created_at TEXT NOT NULL
    );
    CREATE INDEX IF NOT EXISTS idx_orders_user ON orders(user_id, created_at DESC);
`

func (r *SQLiteRepository) SaveWithPayment(ctx context.Context, order *domain.Order) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	_, err = tx.ExecContext(ctx, `
        INSERT INTO orders(id,user_id,amount,description,status,created_at)
        VALUES (?, ?, ?, ?, ?, ?)
    `, order.ID, order.UserID, order.Amount, order.Description, order.Status, order.CreatedAt.Format(timeLayout))
	if err != nil {
		return err
	}

	request := messaging.PaymentRequest{
		OrderID: order.ID,
		UserID:  order.UserID,
		Amount:  order.Amount,
	}
	if err := outbox.Enqueue(ctx, tx, uuid.NewString(), request); err != nil {
		return err
	}
	return tx.Commit()
}

func (r *SQLiteRepository) Complete(ctx context.Context, id string, status domain.Status, reason string) error {
	_, err := r.db.ExecContext(ctx, `
        UPDATE orders SET status = ?, reason = ?
        WHERE id = ? AND status = 'NEW'
    `, status, reason, id)
	return err
}

const selectOrder = `SELECT id,user_id,amount,description,status,reason,created_at FROM orders WHERE user_id = ?`

func (r *SQLiteRepository) Get(ctx context.Context, userID string, id string) (*domain.Order, error) {
	row := r.db.QueryRowContext(ctx, selectOrder+" AND id = ?", userID, id)
	return scanOrder(row)
}

func (r *SQLiteRepository) List(ctx context.Context, userID string) ([]domain.Order, error) {
	rows, err := r.db.QueryContext(ctx, selectOrder+" ORDER BY created_at DESC, rowid DESC", userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	orders := make([]domain.Order, 0)
	for rows.Next() {
		order, err := scanOrder(rows)
		if err != nil {
			return nil, err
		}
		orders = append(orders, *order)
	}
	return orders, rows.Err()
}

func scanOrder(row interface{ Scan(...any) error }) (*domain.Order, error) {
	var order domain.Order
	var createdAt string
	err := row.Scan(&order.ID, &order.UserID, &order.Amount, &order.Description, &order.Status, &order.Reason, &createdAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrOrderNotFound
	}
	if err != nil {
		return nil, err
	}
	order.CreatedAt, err = time.Parse(timeLayout, createdAt)
	return &order, err
}
