package handlers

import (
	"bank-api/internal/services"
	"context"
	"encoding/json"
	"net/http"
	"time"
)

type CardHandler struct {
	svc *services.CardService
}

func NewCardHandler(svc *services.CardService) *CardHandler {
	return &CardHandler{svc: svc}
}

type generateCardRequest struct {
	AccountID string `json:"account_id"`
	Number    string `json:"number"`
	Expiry    string `json:"expiry"`
	CVV       string `json:"cvv"`
}

func (h *CardHandler) GenerateCard(w http.ResponseWriter, r *http.Request) {
	var req generateCardRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "invalid request"})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	card, err := h.svc.GenerateCard(ctx, req.AccountID, req.Number, req.Expiry, req.CVV)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
		return
	}
	writeJSON(w, http.StatusCreated, card)
}

func (h *CardHandler) ListCards(w http.ResponseWriter, r *http.Request) {
	accountID := r.URL.Query().Get("account_id")
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	cards, err := h.svc.GetCardsByAccount(ctx, accountID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, cards)
}
