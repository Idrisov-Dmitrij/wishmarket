package application

import (
	"context"

	"wishmarket/orders_service/internal/domain"
)

type Repository interface {
	SaveWithPayment(ctx context.Context, order *domain.Order) error
	Get(ctx context.Context, userID string, id string) (*domain.Order, error)
	List(ctx context.Context, userID string) ([]domain.Order, error)
	Complete(ctx context.Context, id string, status domain.Status, reason string) error
}
