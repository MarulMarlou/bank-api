package repositories

import (
	"context"
	"database/sql"
	"time"

	"bank-api/internal/models"
)

type paymentScheduleRepo struct {
	db *sql.DB
}

func NewPaymentScheduleRepository(db *sql.DB) PaymentScheduleRepository {
	return &paymentScheduleRepo{db: db}
}

func (r *paymentScheduleRepo) CreateBatch(ctx context.Context, schedules []*models.PaymentSchedule) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	stmt, err := tx.PrepareContext(ctx, `
        INSERT INTO payment_schedules (id, credit_id, due_date, amount, paid, penalty_applied)
        VALUES ($1, $2, $3, $4, $5, $6)
    `)
	if err != nil {
		tx.Rollback()
		return err
	}
	defer stmt.Close()

	for _, s := range schedules {
		_, err := stmt.ExecContext(ctx, s.ID, s.CreditID, s.DueDate, s.Amount, s.Paid, s.PenaltyApplied)
		if err != nil {
			tx.Rollback()
			return err
		}
	}
	return tx.Commit()
}

func (r *paymentScheduleRepo) ListByCredit(ctx context.Context, creditID string) ([]*models.PaymentSchedule, error) {
	query := `
        SELECT id, credit_id, due_date, amount, paid, penalty_applied
        FROM payment_schedules WHERE credit_id = $1 ORDER BY due_date
    `
	rows, err := r.db.QueryContext(ctx, query, creditID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var schedules []*models.PaymentSchedule
	for rows.Next() {
		var s models.PaymentSchedule
		if err := rows.Scan(&s.ID, &s.CreditID, &s.DueDate, &s.Amount, &s.Paid, &s.PenaltyApplied); err != nil {
			return nil, err
		}
		schedules = append(schedules, &s)
	}
	return schedules, nil
}

func (r *paymentScheduleRepo) UpdatePaidStatus(ctx context.Context, id string, paid bool, penaltyApplied bool) error {
	_, err := r.db.ExecContext(ctx, `
        UPDATE payment_schedules SET paid = $1, penalty_applied = $2 WHERE id = $3
    `, paid, penaltyApplied, id)
	return err
}

func (r *paymentScheduleRepo) ListOverdueUnpaid(ctx context.Context, upTo time.Time) ([]*models.PaymentSchedule, error) {
	query := `
        SELECT id, credit_id, due_date, amount, paid, penalty_applied
        FROM payment_schedules
        WHERE due_date < $1 AND paid = false
    `
	rows, err := r.db.QueryContext(ctx, query, upTo)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var schedules []*models.PaymentSchedule
	for rows.Next() {
		var s models.PaymentSchedule
		if err := rows.Scan(&s.ID, &s.CreditID, &s.DueDate, &s.Amount, &s.Paid, &s.PenaltyApplied); err != nil {
			return nil, err
		}
		schedules = append(schedules, &s)
	}
	return schedules, nil
}
