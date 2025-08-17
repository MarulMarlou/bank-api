package services

import (
	"bank-api/internal/repositories"
	"context"
)

type AnalyticsService struct {
	transactionRepo repositories.TransactionRepository
	creditRepo      repositories.CreditRepository
}

func NewAnalyticsService(transactionRepo repositories.TransactionRepository, creditRepo repositories.CreditRepository) *AnalyticsService {
	return &AnalyticsService{transactionRepo: transactionRepo, creditRepo: creditRepo}
}

// Реализуйте методы, например:

// MonthlyIncomeExpense возвращает доходы и расходы за месяц
func (s *AnalyticsService) MonthlyIncomeExpense(ctx context.Context, userID string) (float64, float64, error) {
	// TODO: запросить операции за последние 30 дней, агрегировать суммы по типам IN/OUT
	return 0, 0, nil
}

// CreditLoad возвращает нагрузку по кредитам
func (s *AnalyticsService) CreditLoad(ctx context.Context, userID string) (float64, error) {
	// TODO: собрать данные по кредитам и их остаткам
	return 0, nil
}

// PredictBalance возвращает прогноз баланса на N дней
func (s *AnalyticsService) PredictBalance(ctx context.Context, accountID string, days int) (float64, error) {
	// TODO: учесть планируемые операции и платежи
	return 0, nil
}
