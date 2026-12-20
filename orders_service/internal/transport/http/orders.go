package httptransport

import "net/http"

func (h *Handler) CreateOrder(w http.ResponseWriter, r *http.Request, userID string) {
	var request CreateOrderRequest
	if !readJSON(w, r, &request) {
		return
	}

	order, err := h.service.CreateOrder(r.Context(), userID, request.Amount, request.Description)
	if err != nil {
		handleError(w, err)
		return
	}
	w.Header().Set("Location", "/api/v1/orders/"+order.ID)
	writeJSON(w, http.StatusCreated, orderResponse(order))
}

func (h *Handler) GetOrder(w http.ResponseWriter, r *http.Request, userID string) {
	order, err := h.service.GetOrder(r.Context(), userID, r.PathValue("id"))
	if err != nil {
		handleError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, orderResponse(order))
}

func (h *Handler) ListOrders(w http.ResponseWriter, r *http.Request, userID string) {
	orders, err := h.service.ListOrders(r.Context(), userID)
	if err != nil {
		handleError(w, err)
		return
	}

	response := make([]OrderResponse, 0, len(orders))
	for _, order := range orders {
		response = append(response, orderResponse(&order))
	}
	writeJSON(w, http.StatusOK, response)
}
