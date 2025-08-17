package repositories

import (
	"bank-api/internal/models"
	"context"
	"time"
)

type UserRepository interface {
	Create(ctx context.Context, user *models.User) error
	GetByEmail(ctx context.Context, email string) (*models.User, error)
	GetByUsername(ctx context.Context, username string) (*models.User, error)
}

type AccountRepository interface {
	Create(ctx context.Context, acc *models.Account) error
	GetByID(ctx context.Context, id string) (*models.Account, error)
	ListByUser(ctx context.Context, userID string) ([]*models.Account, error)
	UpdateBalance(ctx context.Context, id string, newBalance float64) error
}

type CardRepository interface {
	Create(ctx context.Context, card *models.Card) error
	ListByAccount(ctx context.Context, accountID string) ([]*models.Card, error)
	GetByID(ctx context.Context, id string) (*models.Card, error)
}

type TransactionRepository interface {
	Create(ctx context.Context, tx *models.Transaction) error
	ListByAccount(ctx context.Context, accountID string) ([]*models.Transaction, error)
}

type CreditRepository interface {
	Create(ctx context.Context, credit *models.Credit) error
	GetByID(ctx context.Context, id string) (*models.Credit, error)
	GetAccountByCreditID(ctx context.Context, creditID string) (*models.Account, error)
	UpdateAccountBalance(ctx context.Context, accountID string, newBalance float64) error
}

type PaymentScheduleRepository interface {
	CreateBatch(ctx context.Context, schedules []*models.PaymentSchedule) error
	ListByCredit(ctx context.Context, creditID string) ([]*models.PaymentSchedule, error)
	UpdatePaidStatus(ctx context.Context, id string, paid bool, penaltyApplied bool) error
	ListOverdueUnpaid(ctx context.Context, upTo time.Time) ([]*models.PaymentSchedule, error)
}
