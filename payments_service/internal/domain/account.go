package domain

type Account struct {
	UserID  string
	Balance int64
}

type Payment struct {
	MessageID string
	OrderID   string
	UserID    string
	Amount    int64
}

const (
	AccountMissing    = "ACCOUNT_NOT_FOUND"
	InsufficientFunds = "INSUFFICIENT_FUNDS"
)
