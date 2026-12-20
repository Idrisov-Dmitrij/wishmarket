package repository

import (
	"context"
	"database/sql"

	"github.com/google/uuid"

	"wishmarket/messaging"
	"wishmarket/messaging/outbox"
	"wishmarket/payments_service/internal/domain"
)

func (r *SQLiteRepository) ProcessOnce(ctx context.Context, payment domain.Payment) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	result, err := tx.ExecContext(ctx, `
        INSERT INTO inbox(message_id,order_id,user_id,amount)
        VALUES (?, ?, ?, ?) ON CONFLICT DO NOTHING
    `, payment.MessageID, payment.OrderID, payment.UserID, payment.Amount)
	if err != nil {
		return err
	}

	count, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return tx.Commit()
	}

	reason, err := debit(ctx, tx, payment)
	if err != nil {
		return err
	}

	event := messaging.PaymentResult{
		OrderID: payment.OrderID,
		Success: reason == "",
		Reason:  reason,
	}
	if err := outbox.Enqueue(ctx, tx, uuid.NewString(), event); err != nil {
		return err
	}

	return tx.Commit()
}

func debit(ctx context.Context, tx *sql.Tx, payment domain.Payment) (string, error) {
	result, err := tx.ExecContext(ctx, `
        UPDATE accounts SET balance = balance - ?
        WHERE user_id = ? AND balance >= ?
    `, payment.Amount, payment.UserID, payment.Amount)
	if err != nil {
		return "", err
	}

	count, err := result.RowsAffected()
	if err != nil {
		return "", err
	}
	if count == 1 {
		return "", nil
	}

	var exists bool
	err = tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM accounts WHERE user_id = ?)", payment.UserID).Scan(&exists)
	if err != nil {
		return "", err
	}
	if !exists {
		return domain.AccountMissing, nil
	}
	return domain.InsufficientFunds, nil
}
