package application

import (
	"context"

	"wishmarket/payments_service/internal/domain"
)

type Service struct {
	repository Repository
}

func NewService(repository Repository) *Service {
	return &Service{repository: repository}
}

func (s *Service) CreateAccount(ctx context.Context, userID string) (*domain.Account, error) {
	if err := s.repository.Create(ctx, userID); err != nil {
		return nil, err
	}
	return &domain.Account{UserID: userID}, nil
}

func (s *Service) GetBalance(ctx context.Context, userID string) (*domain.Account, error) {
	return s.repository.Get(ctx, userID)
}

func (s *Service) TopUp(ctx context.Context, userID string, amount int64) (*domain.Account, error) {
	if amount <= 0 {
		return nil, domain.ErrInvalidAmount
	}
	return s.repository.Credit(ctx, userID, amount)
}

func (s *Service) ProcessPayment(ctx context.Context, payment domain.Payment) error {
	if payment.Amount <= 0 {
		return domain.ErrInvalidAmount
	}
	return s.repository.ProcessOnce(ctx, payment)
}
