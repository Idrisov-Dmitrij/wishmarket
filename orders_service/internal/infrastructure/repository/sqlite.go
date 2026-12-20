package repository

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"

	"wishmarket/messaging/outbox"
	"wishmarket/orders_service/internal/application"
)

type SQLiteRepository struct {
	db *sql.DB
}

var _ application.Repository = (*SQLiteRepository)(nil)

const timeLayout = "2006-01-02T15:04:05.000000000Z"

func NewSQLiteRepository(
	ctx context.Context,
	path string,
) (*SQLiteRepository, error) {

	absolutePath, err := filepath.Abs(path)
	if err != nil {
		return nil, fmt.Errorf("resolve database path: %w", err)
	}

	if err := os.MkdirAll(filepath.Dir(absolutePath), 0750); err != nil {
		return nil, fmt.Errorf("create database directory: %w", err)
	}

	dsn := url.URL{
		Scheme: "file",
		Path:   absolutePath,
	}

	params := dsn.Query()
	params.Set("_txlock", "immediate")
	params.Add("_pragma", "synchronous(FULL)")
	params.Add("_pragma", "foreign_keys(1)")
	params.Add("_pragma", "busy_timeout(5000)")
	dsn.RawQuery = params.Encode()

	db, err := sql.Open("sqlite", dsn.String())
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}

	db.SetMaxOpenConns(1)

	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("connect to database: %w", err)
	}

	repository := &SQLiteRepository{
		db: db,
	}

	if err := repository.initSchema(ctx); err != nil {
		db.Close()
		return nil, err
	}

	return repository, nil
}

func (r *SQLiteRepository) initSchema(ctx context.Context) error {
	_, err := r.db.ExecContext(ctx, schema+outbox.Schema)
	if err != nil {
		return fmt.Errorf("initialize database schema: %w", err)
	}
	return nil
}

func (r *SQLiteRepository) Close() error {
	return r.db.Close()
}

func (r *SQLiteRepository) Outbox() outbox.Store {
	return outbox.Store{DB: r.db}
}
