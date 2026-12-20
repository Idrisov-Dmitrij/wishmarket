package outbox

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
)

const Schema = `CREATE TABLE IF NOT EXISTS outbox (
    id TEXT PRIMARY KEY NOT NULL,
    payload BLOB NOT NULL,
    sent_at TEXT
);
CREATE INDEX IF NOT EXISTS idx_outbox_pending ON outbox(sent_at) WHERE sent_at IS NULL;`

func Enqueue(ctx context.Context, tx *sql.Tx, id string, event any) error {
	body, err := json.Marshal(event)
	if err != nil {
		return err
	}

	_, err = tx.ExecContext(ctx, "INSERT INTO outbox(id, payload) VALUES (?, ?)", id, body)
	return err
}

type Message struct {
	ID   string
	Body []byte
}

type Store struct {
	DB *sql.DB
}

func (s Store) Next(ctx context.Context) (*Message, error) {
	var message Message
	err := s.DB.QueryRowContext(ctx, `
        SELECT id, payload FROM outbox
        WHERE sent_at IS NULL ORDER BY rowid LIMIT 1
    `).Scan(&message.ID, &message.Body)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &message, nil
}

func (s Store) MarkSent(ctx context.Context, id string) error {
	_, err := s.DB.ExecContext(ctx, `
        UPDATE outbox SET sent_at = CURRENT_TIMESTAMP WHERE id = ?
    `, id)
	return err
}
