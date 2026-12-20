package httptransport

import "net/http"

func NewRouter(handler *Handler) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", handler.Health)

	mux.HandleFunc(
		"POST /api/v1/accounts",
		withUser(handler.CreateAccount),
	)

	mux.HandleFunc(
		"POST /api/v1/accounts/top-up",
		withUser(handler.TopUp),
	)

	mux.HandleFunc(
		"GET /api/v1/accounts/balance",
		withUser(handler.GetBalance),
	)

	return mux
}
