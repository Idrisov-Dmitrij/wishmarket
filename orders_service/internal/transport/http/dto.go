package httptransport

import (
	"time"

	"wishmarket/orders_service/internal/domain"
)

type ErrorResponse struct {
	Error ErrorDetails `json:"error"`
}

type ErrorDetails struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type CreateOrderRequest struct {
	Amount      int64  `json:"amount"`
	Description string `json:"description"`
}

type OrderResponse struct {
	ID          string        `json:"id"`
	UserID      string        `json:"user_id"`
	Amount      int64         `json:"amount"`
	Description string        `json:"description"`
	Status      domain.Status `json:"status"`
	Reason      string        `json:"reason,omitempty"`
	CreatedAt   time.Time     `json:"created_at"`
}

func orderResponse(order *domain.Order) OrderResponse {
	return OrderResponse{
		ID:          order.ID,
		UserID:      order.UserID,
		Amount:      order.Amount,
		Description: order.Description,
		Status:      order.Status,
		Reason:      order.Reason,
		CreatedAt:   order.CreatedAt,
	}
}
