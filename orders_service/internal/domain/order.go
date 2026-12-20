package domain

import (
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
)

type Status string

const (
	New       Status = "NEW"
	Finished  Status = "FINISHED"
	Cancelled Status = "CANCELLED"
)

type Order struct {
	ID          string
	UserID      string
	Amount      int64
	Description string
	Status      Status
	Reason      string
	CreatedAt   time.Time
}

func NewOrder(userID string, amount int64, description string) (*Order, error) {
	if strings.TrimSpace(userID) == "" || utf8.RuneCountInString(userID) > 128 {
		return nil, ErrInvalidUser
	}
	if amount <= 0 {
		return nil, ErrInvalidAmount
	}
	description = strings.TrimSpace(description)
	if description == "" || utf8.RuneCountInString(description) > 500 {
		return nil, ErrInvalidDescription
	}

	return &Order{
		ID:          uuid.NewString(),
		UserID:      userID,
		Amount:      amount,
		Description: description,
		Status:      New,
		CreatedAt:   time.Now().UTC(),
	}, nil
}
