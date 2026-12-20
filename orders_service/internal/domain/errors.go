package domain

import "errors"

var (
	ErrInvalidUser        = errors.New("user ID must contain 1 to 128 characters")
	ErrInvalidAmount      = errors.New("amount must be a positive integer in kopecks")
	ErrInvalidDescription = errors.New("description must contain 1 to 500 characters")
	ErrOrderNotFound      = errors.New("order not found")
)
