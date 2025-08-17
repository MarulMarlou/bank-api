package handlers

import (
	"bank-api/internal/services"
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/gorilla/mux"
)

type CreditHandler struct {
	svc *services.CreditService
}

func NewCreditHandler(svc *services.CreditService) *CreditHandler {
	return &CreditHandler{svc: svc}
}

type createCreditRequest struct {
	AccountID  string  `json:"account_id"`
	Principal  float64 `json:"principal"`
	AnnualRate float64 `json:"annual_rate"`
	TermMonths int     `json:"term_months"`
}

// CreateCredit
func (h *CreditHandler) CreateCredit(w http.ResponseWriter, r *http.Request) {
	var req createCreditRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "invalid request"})
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	credit, err := h.svc.CreateCredit(ctx, req.AccountID, req.Principal, req.AnnualRate, req.TermMonths)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
		return
	}
	writeJSON(w, http.StatusCreated, credit)
}

// GetPaymentSchedule
func (h *CreditHandler) GetPaymentSchedule(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	creditID := vars["creditId"]

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	sched, err := h.svc.GetPaymentSchedule(ctx, creditID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, sched)
}
