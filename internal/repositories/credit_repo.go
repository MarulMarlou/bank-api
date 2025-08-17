package repositories

import (
	"bank-api/internal/models"
	"context"
	"database/sql"
	"fmt"
)

type creditRepo struct {
	db *sql.DB
}

func NewCreditRepository(db *sql.DB) CreditRepository {
	return &creditRepo{db: db}
}

func (r *creditRepo) Create(ctx context.Context, credit *models.Credit) error {
	query := `
        INSERT INTO credits (id, account_id, principal, rate, term_months, created_at)
        VALUES ($1, $2, $3, $4, $5, now())
    `
	_, err := r.db.ExecContext(ctx, query, credit.ID, credit.AccountID, credit.Principal, credit.Rate, credit.TermMonths)
	if err != nil {
		return fmt.Errorf("CreditRepository.Create: %w", err)
	}
	return nil
}

func (r *creditRepo) GetByID(ctx context.Context, id string) (*models.Credit, error) {
	query := `
        SELECT id, account_id, principal, rate, term_months, created_at
        FROM credits WHERE id = $1
    `
	row := r.db.QueryRowContext(ctx, query, id)
	var credit models.Credit
	err := row.Scan(&credit.ID, &credit.AccountID, &credit.Principal, &credit.Rate, &credit.TermMonths, &credit.CreatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("CreditRepository.GetByID: %w", err)
	}
	return &credit, nil
}

func (r *creditRepo) GetAccountByCreditID(ctx context.Context, creditID string) (*models.Account, error) {
	query := `
        SELECT a.id, a.user_id, a.balance, a.currency, a.created_at
        FROM accounts a
        JOIN credits c ON a.id = c.account_id
        WHERE c.id = $1
    `
	row := r.db.QueryRowContext(ctx, query, creditID)
	var acc models.Account
	err := row.Scan(&acc.ID, &acc.UserID, &acc.Balance, &acc.Currency, &acc.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &acc, nil
}

func (r *creditRepo) UpdateAccountBalance(ctx context.Context, accountID string, newBalance float64) error {
	_, err := r.db.ExecContext(ctx, `
        UPDATE accounts SET balance = $1 WHERE id = $2
    `, newBalance, accountID)
	return err
}
