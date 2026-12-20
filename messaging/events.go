package messaging

const (
	PaymentRequests = "payment.requests.v1"
	PaymentResults  = "payment.results.v1"
)

type PaymentRequest struct {
	OrderID string `json:"order_id"`
	UserID  string `json:"user_id"`
	Amount  int64  `json:"amount"`
}

type PaymentResult struct {
	OrderID string `json:"order_id"`
	Success bool   `json:"success"`
	Reason  string `json:"reason,omitempty"`
}
