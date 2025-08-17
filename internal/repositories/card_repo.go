package repositories

import (
	"bank-api/internal/models"
	"context"
	"database/sql"
	"fmt"
)

type cardRepo struct {
	db *sql.DB
}

func NewCardRepository(db *sql.DB) CardRepository {
	return &cardRepo{db: db}
}

func (r *cardRepo) Create(ctx context.Context, card *models.Card) error {
	query := `
        INSERT INTO cards (id, account_id, number_pgpencrypted, expiry_pgpencrypted, cvv_hash, hmac, created_at)
        VALUES ($1, $2, $3, $4, $5, $6, now())
    `
	_, err := r.db.ExecContext(ctx, query,
		card.ID, card.AccountID, card.NumberPGP, card.ExpiryPGP, card.CVVHash, card.HMAC,
	)
	if err != nil {
		return fmt.Errorf("CardRepository.Create: %w", err)
	}
	return nil
}

func (r *cardRepo) ListByAccount(ctx context.Context, accountID string) ([]*models.Card, error) {
	query := `
        SELECT id, account_id, number_pgpencrypted, expiry_pgpencrypted, cvv_hash, hmac, created_at
        FROM cards WHERE account_id = $1
    `
	rows, err := r.db.QueryContext(ctx, query, accountID)
	if err != nil {
		return nil, fmt.Errorf("CardRepository.ListByAccount: %w", err)
	}
	defer rows.Close()

	var cards []*models.Card
	for rows.Next() {
		var c models.Card
		if err := rows.Scan(&c.ID, &c.AccountID, &c.NumberPGP, &c.ExpiryPGP, &c.CVVHash, &c.HMAC, &c.CreatedAt); err != nil {
			return nil, fmt.Errorf("CardRepository scan: %w", err)
		}
		cards = append(cards, &c)
	}
	return cards, nil
}

func (r *cardRepo) GetByID(ctx context.Context, id string) (*models.Card, error) {
	query := `
        SELECT id, account_id, number_pgpencrypted, expiry_pgpencrypted, cvv_hash, hmac, created_at
        FROM cards WHERE id = $1
    `
	row := r.db.QueryRowContext(ctx, query, id)
	var c models.Card
	if err := row.Scan(&c.ID, &c.AccountID, &c.NumberPGP, &c.ExpiryPGP, &c.CVVHash, &c.HMAC, &c.CreatedAt); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("CardRepository.GetByID: %w", err)
	}
	return &c, nil
}
