package models

import "time"

type Credit struct {
	ID         string    `json:"id" db:"id"`
	AccountID  string    `json:"account_id" db:"account_id"`
	Principal  float64   `json:"principal" db:"principal"`
	Rate       float32   `json:"rate" db:"rate"`
	TermMonths int       `json:"term_months" db:"term_months"`
	CreatedAt  time.Time `json:"created_at" db:"created_at"`
}
