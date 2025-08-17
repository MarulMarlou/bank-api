package models

import "time"

type PaymentSchedule struct {
	ID             string    `json:"id" db:"id"`
	CreditID       string    `json:"credit_id" db:"credit_id"`
	DueDate        time.Time `json:"due_date" db:"due_date"`
	Amount         float64   `json:"amount" db:"amount"`
	Paid           bool      `json:"paid" db:"paid"`
	PenaltyApplied bool      `json:"penalty_applied" db:"penalty_applied"`
}
