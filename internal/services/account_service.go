package services

import (
	"bank-api/internal/models"
	"bank-api/internal/repositories"
	"context"
	"github.com/google/uuid"
)

type AccountService struct {
	repo repositories.AccountRepository
}

func NewAccountService(repo repositories.AccountRepository) *AccountService {
	return &AccountService{repo: repo}
}

func (s *AccountService) CreateAccount(ctx context.Context, userID string) (*models.Account, error) {
	acc := &models.Account{
		ID:       uuid.NewString(),
		UserID:   userID,
		Balance:  0,
		Currency: "RUB",
	}
	if err := s.repo.Create(ctx, acc); err != nil {
		return nil, err
	}
	return acc, nil
}

func (s *AccountService) GetUserAccounts(ctx context.Context, userID string) ([]*models.Account, error) {
	return s.repo.ListByUser(ctx, userID)
}

func (s *AccountService) Deposit(ctx context.Context, accountID string, amount float64) (*models.Account, error) {
	acc, err := s.repo.GetByID(ctx, accountID)
	if err != nil || acc == nil {
		return nil, ErrAccountNotFound
	}
	acc.Balance += amount
	if err := s.repo.UpdateBalance(ctx, accountID, acc.Balance); err != nil {
		return nil, err
	}
	return acc, nil
}

func (s *AccountService) Withdraw(ctx context.Context, accountID string, amount float64) (*models.Account, error) {
	acc, err := s.repo.GetByID(ctx, accountID)
	if err != nil || acc == nil {
		return nil, ErrAccountNotFound
	}
	if acc.Balance < amount {
		return nil, ErrInsufficientFunds
	}
	acc.Balance -= amount
	if err := s.repo.UpdateBalance(ctx, accountID, acc.Balance); err != nil {
		return nil, err
	}
	return acc, nil
}
