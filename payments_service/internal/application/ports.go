package application

import (
	"context"

	"wishmarket/payments_service/internal/domain"
)

type Repository interface {
	Create(ctx context.Context, userID string) error
	Get(ctx context.Context, userID string) (*domain.Account, error)
	Credit(ctx context.Context, userID string, amount int64) (*domain.Account, error)
	ProcessOnce(ctx context.Context, payment domain.Payment) error
}
