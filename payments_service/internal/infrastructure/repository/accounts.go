package repository

import (
	"context"
	"database/sql"
	"errors"
	"math"

	"wishmarket/payments_service/internal/domain"
)

const schema = `
    CREATE TABLE IF NOT EXISTS accounts (
        user_id TEXT PRIMARY KEY NOT NULL,
        balance INTEGER NOT NULL DEFAULT 0 CHECK (balance >= 0 AND typeof(balance)='integer')
    );
    CREATE TABLE IF NOT EXISTS inbox (
        message_id TEXT PRIMARY KEY NOT NULL,
        order_id TEXT NOT NULL UNIQUE,
        user_id TEXT NOT NULL,
        amount INTEGER NOT NULL CHECK (amount > 0),
        processed_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP
    );
`

func (r *SQLiteRepository) Create(ctx context.Context, userID string) error {
	result, err := r.db.ExecContext(ctx, "INSERT INTO accounts(user_id) VALUES (?) ON CONFLICT DO NOTHING", userID)
	if err != nil {
		return err
	}

	count, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return domain.ErrAccountExists
	}
	return nil
}

func (r *SQLiteRepository) Get(ctx context.Context, userID string) (*domain.Account, error) {
	account := &domain.Account{UserID: userID}
	err := r.db.QueryRowContext(ctx, "SELECT balance FROM accounts WHERE user_id = ?", userID).Scan(&account.Balance)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrAccountNotFound
	}
	if err != nil {
		return nil, err
	}
	return account, nil
}

func (r *SQLiteRepository) Credit(ctx context.Context, userID string, amount int64) (*domain.Account, error) {
	account := &domain.Account{UserID: userID}
	err := r.db.QueryRowContext(ctx, `
        UPDATE accounts SET balance = balance + ?
        WHERE user_id = ? AND balance <= ?
        RETURNING balance
    `, amount, userID, math.MaxInt64-amount).Scan(&account.Balance)
	if errors.Is(err, sql.ErrNoRows) {
		if _, err := r.Get(ctx, userID); err != nil {
			return nil, err
		}
		return nil, domain.ErrBalanceOverflow
	}
	if err != nil {
		return nil, err
	}
	return account, nil
}
