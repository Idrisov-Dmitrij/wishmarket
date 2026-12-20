package events

import (
	"context"
	"encoding/json"
	"strings"
	"unicode/utf8"

	"wishmarket/messaging"
	"wishmarket/messaging/rabbitmq"
	"wishmarket/payments_service/internal/application"
	"wishmarket/payments_service/internal/domain"
)

func NewHandler(service *application.Service) rabbitmq.Handler {
	return func(ctx context.Context, messageID string, body []byte) error {
		var request messaging.PaymentRequest
		if err := json.Unmarshal(body, &request); err != nil || messageID == "" || request.OrderID == "" {
			return rabbitmq.ErrInvalidMessage
		}
		if strings.TrimSpace(request.UserID) == "" || utf8.RuneCountInString(request.UserID) > 128 || request.Amount <= 0 {
			return rabbitmq.ErrInvalidMessage
		}

		return service.ProcessPayment(ctx, domain.Payment{
			MessageID: messageID,
			OrderID:   request.OrderID,
			UserID:    request.UserID,
			Amount:    request.Amount,
		})
	}
}
