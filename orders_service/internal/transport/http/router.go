package httptransport

import "net/http"

func NewRouter(handler *Handler) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", handler.Health)

	mux.HandleFunc(
		"POST /api/v1/orders",
		withUser(handler.CreateOrder),
	)

	mux.HandleFunc(
		"GET /api/v1/orders",
		withUser(handler.ListOrders),
	)

	mux.HandleFunc(
		"GET /api/v1/orders/{id}",
		withUser(handler.GetOrder),
	)

	return mux
}
