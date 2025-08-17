package repositories

import (
	"bank-api/internal/models"
	"context"
	"database/sql"
	"fmt"
)

type transactionRepo struct {
	db *sql.DB
}

func NewTransactionRepository(db *sql.DB) TransactionRepository {
	return &transactionRepo{db: db}
}

func (r *transactionRepo) Create(ctx context.Context, tx *models.Transaction) error {
	query := `
        INSERT INTO transactions (id, account_id, type, amount, metadata, created_at)
        VALUES ($1, $2, $3, $4, $5, now())
    `
	_, err := r.db.ExecContext(ctx, query, tx.ID, tx.AccountID, tx.Type, tx.Amount, tx.Metadata)
	if err != nil {
		return fmt.Errorf("TransactionRepository.Create: %w", err)
	}
	return nil
}

func (r *transactionRepo) ListByAccount(ctx context.Context, accountID string) ([]*models.Transaction, error) {
	query := `
        SELECT id, account_id, type, amount, metadata, created_at
        FROM transactions WHERE account_id = $1 ORDER BY created_at DESC
    `
	rows, err := r.db.QueryContext(ctx, query, accountID)
	if err != nil {
		return nil, fmt.Errorf("TransactionRepository.ListByAccount: %w", err)
	}
	defer rows.Close()

	var list []*models.Transaction
	for rows.Next() {
		var t models.Transaction
		if err := rows.Scan(&t.ID, &t.AccountID, &t.Type, &t.Amount, &t.Metadata, &t.CreatedAt); err != nil {
			return nil, fmt.Errorf("TransactionRepository scan: %w", err)
		}
		list = append(list, &t)
	}
	return list, nil
}
