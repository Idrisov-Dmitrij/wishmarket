package events

import (
	"context"
	"encoding/json"

	"wishmarket/messaging"
	"wishmarket/messaging/rabbitmq"
	"wishmarket/orders_service/internal/application"
)

func NewHandler(service *application.Service) rabbitmq.Handler {
	return func(ctx context.Context, messageID string, body []byte) error {
		var result messaging.PaymentResult
		if err := json.Unmarshal(body, &result); err != nil || messageID == "" || result.OrderID == "" {
			return rabbitmq.ErrInvalidMessage
		}
		if result.Success && result.Reason != "" || !result.Success && result.Reason == "" {
			return rabbitmq.ErrInvalidMessage
		}
		return service.ApplyPayment(ctx, result.OrderID, result.Success, result.Reason)
	}
}
