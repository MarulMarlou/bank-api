package services

import (
	"bank-api/internal/repositories"
	"context"
	"database/sql"
	"github.com/google/uuid"
)

type TransactionService struct {
	accountRepo     repositories.AccountRepository
	transactionRepo repositories.TransactionRepository
	db              *sql.DB
}

func NewTransactionService(accountRepo repositories.AccountRepository, transactionRepo repositories.TransactionRepository, db *sql.DB) *TransactionService {
	return &TransactionService{
		accountRepo:     accountRepo,
		transactionRepo: transactionRepo,
		db:              db,
	}
}

// Transfer переводит средства между счетами в транзакции
func (s *TransactionService) Transfer(ctx context.Context, fromAccountID, toAccountID string, amount float64) error {
	fromAcc, err := s.accountRepo.GetByID(ctx, fromAccountID)
	if err != nil || fromAcc == nil {
		return ErrAccountNotFound
	}
	toAcc, err := s.accountRepo.GetByID(ctx, toAccountID)
	if err != nil || toAcc == nil {
		return ErrAccountNotFound
	}
	if fromAcc.Balance < amount {
		return ErrInsufficientFunds
	}

	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelSerializable})
	if err != nil {
		return err
	}

	defer func() {
		if p := recover(); p != nil {
			tx.Rollback()
			panic(p)
		}
	}()

	// Списываем со счёта отправителя
	_, err = tx.ExecContext(ctx, "UPDATE accounts SET balance = balance - $1 WHERE id = $2", amount, fromAccountID)
	if err != nil {
		tx.Rollback()
		return err
	}

	// Зачисляем на счёт получателя
	_, err = tx.ExecContext(ctx, "UPDATE accounts SET balance = balance + $1 WHERE id = $2", amount, toAccountID)
	if err != nil {
		tx.Rollback()
		return err
	}

	// Записываем транзакцию списания
	_, err = tx.ExecContext(ctx, `
        INSERT INTO transactions (id, account_id, type, amount, metadata, created_at)
        VALUES ($1, $2, $3, $4, $5, now())`,
		uuid.NewString(), fromAccountID, "transfer_out", amount, `{"to_account":"`+toAccountID+`"}`)
	if err != nil {
		tx.Rollback()
		return err
	}

	// Записываем транзакцию зачисления
	_, err = tx.ExecContext(ctx, `
        INSERT INTO transactions (id, account_id, type, amount, metadata, created_at)
        VALUES ($1, $2, $3, $4, $5, now())`,
		uuid.NewString(), toAccountID, "transfer_in", amount, `{"from_account":"`+fromAccountID+`"}`)
	if err != nil {
		tx.Rollback()
		return err
	}

	return tx.Commit()
}

// Deposit пополняет счёт
func (s *TransactionService) Deposit(ctx context.Context, accountID string, amount float64) error {
	acc, err := s.accountRepo.GetByID(ctx, accountID)
	if err != nil || acc == nil {
		return ErrAccountNotFound
	}

	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelSerializable})
	if err != nil {
		return err
	}
	defer func() {
		if p := recover(); p != nil {
			tx.Rollback()
			panic(p)
		}
	}()

	_, err = tx.ExecContext(ctx, "UPDATE accounts SET balance = balance + $1 WHERE id = $2", amount, accountID)
	if err != nil {
		tx.Rollback()
		return err
	}

	_, err = tx.ExecContext(ctx, `
        INSERT INTO transactions (id, account_id, type, amount, created_at)
        VALUES ($1, $2, $3, $4, now())
    `, uuid.NewString(), accountID, "deposit", amount)
	if err != nil {
		tx.Rollback()
		return err
	}

	return tx.Commit()
}

// Withdraw списывает средства со счёта
func (s *TransactionService) Withdraw(ctx context.Context, accountID string, amount float64) error {
	acc, err := s.accountRepo.GetByID(ctx, accountID)
	if err != nil || acc == nil {
		return ErrAccountNotFound
	}
	if acc.Balance < amount {
		return ErrInsufficientFunds
	}

	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelSerializable})
	if err != nil {
		return err
	}
	defer func() {
		if p := recover(); p != nil {
			tx.Rollback()
			panic(p)
		}
	}()

	_, err = tx.ExecContext(ctx, "UPDATE accounts SET balance = balance - $1 WHERE id = $2", amount, accountID)
	if err != nil {
		tx.Rollback()
		return err
	}

	_, err = tx.ExecContext(ctx, `
        INSERT INTO transactions (id, account_id, type, amount, created_at)
        VALUES ($1, $2, $3, $4, now())
    `, uuid.NewString(), accountID, "withdrawal", amount)
	if err != nil {
		tx.Rollback()
		return err
	}

	return tx.Commit()
}
