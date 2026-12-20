package application

import (
	"context"

	"wishmarket/orders_service/internal/domain"
)

type Service struct {
	repository Repository
}

func NewService(repository Repository) *Service {
	return &Service{repository: repository}
}

func (s *Service) CreateOrder(
	ctx context.Context,
	userID string,
	amount int64,
	description string,
) (*domain.Order, error) {
	order, err := domain.NewOrder(userID, amount, description)
	if err != nil {
		return nil, err
	}

	if err := s.repository.SaveWithPayment(ctx, order); err != nil {
		return nil, err
	}
	return order, nil
}

func (s *Service) GetOrder(ctx context.Context, userID string, id string) (*domain.Order, error) {
	return s.repository.Get(ctx, userID, id)
}

func (s *Service) ListOrders(ctx context.Context, userID string) ([]domain.Order, error) {
	return s.repository.List(ctx, userID)
}

func (s *Service) ApplyPayment(ctx context.Context, id string, success bool, reason string) error {
	if success {
		return s.repository.Complete(ctx, id, domain.Finished, "")
	}
	return s.repository.Complete(ctx, id, domain.Cancelled, reason)
}
