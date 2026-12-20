package httptransport

type ErrorResponse struct {
	Error ErrorDetails `json:"error"`
}

type ErrorDetails struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type TopUpRequest struct {
	Amount int64 `json:"amount"`
}

type AccountResponse struct {
	UserID  string `json:"user_id"`
	Balance int64  `json:"balance"`
}
