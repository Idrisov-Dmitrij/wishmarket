package httptransport

import "net/http"

func (h *Handler) CreateAccount(w http.ResponseWriter, r *http.Request, userID string) {
	account, err := h.service.CreateAccount(r.Context(), userID)
	if err != nil {
		handleError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, AccountResponse{UserID: account.UserID, Balance: account.Balance})
}

func (h *Handler) TopUp(w http.ResponseWriter, r *http.Request, userID string) {
	var request TopUpRequest
	if !readJSON(w, r, &request) {
		return
	}

	account, err := h.service.TopUp(r.Context(), userID, request.Amount)
	if err != nil {
		handleError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, AccountResponse{UserID: account.UserID, Balance: account.Balance})
}

func (h *Handler) GetBalance(w http.ResponseWriter, r *http.Request, userID string) {
	account, err := h.service.GetBalance(r.Context(), userID)
	if err != nil {
		handleError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, AccountResponse{UserID: account.UserID, Balance: account.Balance})
}
