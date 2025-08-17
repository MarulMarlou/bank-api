package handlers

import (
	"bank-api/internal/services"
	"context"
	"net/http"
	"strconv"
	"time"
)

type AnalyticsHandler struct {
	svc *services.AnalyticsService
}

func NewAnalyticsHandler(svc *services.AnalyticsService) *AnalyticsHandler {
	return &AnalyticsHandler{svc: svc}
}

// GetAnalytics
func (h *AnalyticsHandler) GetAnalytics(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("userID").(string) // теперь используется

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	income, expense, err := h.svc.MonthlyIncomeExpense(ctx, userID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
		return
	}
	load, err := h.svc.CreditLoad(ctx, userID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
		return
	}
	resp := map[string]interface{}{
		"income":      income,
		"expense":     expense,
		"credit_load": load,
	}
	writeJSON(w, http.StatusOK, resp)
}

// PredictBalance
func (h *AnalyticsHandler) PredictBalance(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("userID").(string)

	accountID := r.URL.Query().Get("account_id")
	daysParam := r.URL.Query().Get("days")
	days, err := strconv.Atoi(daysParam)
	if err != nil || days < 1 {
		days = 30
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	bal, err := h.svc.PredictBalance(ctx, accountID, days)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"predicted_balance": bal, "user_id": userID})
}
