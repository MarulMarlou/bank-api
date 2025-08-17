package handlers

import (
	"bank-api/internal/services"
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/gorilla/mux"
)

type AccountHandler struct {
	svc *services.AccountService
}

func NewAccountHandler(svc *services.AccountService) *AccountHandler {
	return &AccountHandler{svc: svc}
}

// CreateAccount
func (h *AccountHandler) CreateAccount(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("userID").(string)

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	acc, err := h.svc.CreateAccount(ctx, userID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
		return
	}
	writeJSON(w, http.StatusCreated, acc)
}

// ListAccounts
func (h *AccountHandler) ListAccounts(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("userID").(string)

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	list, err := h.svc.GetUserAccounts(ctx, userID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, list)
}

// Deposit/Withdraw request
type amountRequest struct {
	Amount float64 `json:"amount"`
}

// Deposit
func (h *AccountHandler) Deposit(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	accountID := vars["id"]

	var req amountRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "invalid request"})
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	acc, err := h.svc.Deposit(ctx, accountID, req.Amount)
	if err != nil {
		code := http.StatusBadRequest
		if err == services.ErrAccountNotFound {
			code = http.StatusNotFound
		}
		writeJSON(w, code, ErrorResponse{Error: err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, acc)
}

// Withdraw
func (h *AccountHandler) Withdraw(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	accountID := vars["id"]

	var req amountRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "invalid request"})
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	acc, err := h.svc.Withdraw(ctx, accountID, req.Amount)
	if err != nil {
		code := http.StatusBadRequest
		if err == services.ErrInsufficientFunds {
			code = http.StatusPaymentRequired
		} else if err == services.ErrAccountNotFound {
			code = http.StatusNotFound
		}
		writeJSON(w, code, ErrorResponse{Error: err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, acc)
}
