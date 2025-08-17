package repositories

import (
	"bank-api/internal/models"
	"context"
	"database/sql"
	"fmt"
)

type AccountRepo struct {
	Db *sql.DB
}

func NewAccountRepository(db *sql.DB) AccountRepository {
	return &AccountRepo{Db: db}
}

func (r *AccountRepo) Create(ctx context.Context, acc *models.Account) error {
	query := `
    INSERT INTO accounts (id, user_id, balance, currency, created_at)
    VALUES ($1, $2, $3, $4, now())
    `
	_, err := r.Db.ExecContext(ctx, query,
		acc.ID, acc.UserID, acc.Balance, acc.Currency,
	)
	if err != nil {
		return fmt.Errorf("AccountRepository.Create: %w", err)
	}
	return nil
}

func (r *AccountRepo) GetByID(ctx context.Context, id string) (*models.Account, error) {
	query := `
    SELECT id, user_id, balance, currency, created_at
    FROM accounts WHERE id = $1
    `
	row := r.Db.QueryRowContext(ctx, query, id)
	var a models.Account
	if err := row.Scan(&a.ID, &a.UserID, &a.Balance, &a.Currency, &a.CreatedAt); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("AccountRepository.GetByID: %w", err)
	}
	return &a, nil
}

func (r *AccountRepo) ListByUser(ctx context.Context, userID string) ([]*models.Account, error) {
	query := `
    SELECT id, user_id, balance, currency, created_at
    FROM accounts WHERE user_id = $1
    `
	rows, err := r.Db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("AccountRepository.ListByUser: %w", err)
	}
	defer rows.Close()

	var accounts []*models.Account
	for rows.Next() {
		var a models.Account
		if err := rows.Scan(&a.ID, &a.UserID, &a.Balance, &a.Currency, &a.CreatedAt); err != nil {
			return nil, fmt.Errorf("AccountRepository.ListByUser scan: %w", err)
		}
		accounts = append(accounts, &a)
	}
	return accounts, nil
}

func (r *AccountRepo) UpdateBalance(ctx context.Context, id string, newBalance float64) error {
	query := `
    UPDATE accounts SET balance = $1 WHERE id = $2
    `
	_, err := r.Db.ExecContext(ctx, query, newBalance, id)
	if err != nil {
		return fmt.Errorf("AccountRepository.UpdateBalance: %w", err)
	}
	return nil
}
