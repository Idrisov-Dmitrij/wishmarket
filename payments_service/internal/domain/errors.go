package domain

import "errors"

var (
	ErrInvalidUser     = errors.New("user ID must contain 1 to 128 characters")
	ErrInvalidAmount   = errors.New("amount must be a positive integer in kopecks")
	ErrAccountExists   = errors.New("account already exists")
	ErrAccountNotFound = errors.New("account not found")
	ErrBalanceOverflow = errors.New("balance limit exceeded")
)
