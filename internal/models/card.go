package models

import "time"

type Card struct {
	ID        string    `json:"id" db:"id"`
	AccountID string    `json:"account_id" db:"account_id"`
	NumberPGP []byte    `json:"-" db:"number_pgpencrypted"`
	ExpiryPGP []byte    `json:"-" db:"expiry_pgpencrypted"`
	CVVHash   string    `json:"-" db:"cvv_hash"`
	HMAC      string    `json:"-" db:"hmac"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}
