package scheduler

import (
	"bank-api/internal/services"
	"context"
	"github.com/sirupsen/logrus"
	"time"
)

// StartCreditOverdueProcessor запускает периодическую обработку просроченных платежей.
// Интервал — каждые 12 часов.
func StartCreditOverdueProcessor(ctx context.Context, creditSvc *services.CreditService) {
	ticker := time.NewTicker(12 * time.Hour)
	go func() {
		logrus.Info("Credit overdue processor started: interval 12h")
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				logrus.Info("Credit overdue processor stopped")
				return
			case <-ticker.C:
				logrus.Info("Processing overdue credit payments...")
				if err := creditSvc.ProcessOverduePayments(ctx); err != nil {
					logrus.Errorf("Error processing overdue payments: %v", err)
				} else {
					logrus.Info("Overdue payments processed successfully")
				}
			}
		}
	}()
}
