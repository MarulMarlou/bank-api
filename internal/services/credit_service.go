package services

import (
	"context"
	"errors"
	"math"
	"time"

	"bank-api/internal/models"
	"bank-api/internal/repositories"
	"github.com/google/uuid"
)

var ErrCreditNotFound = errors.New("кредит не найден")

type CreditService struct {
	creditRepo   repositories.CreditRepository
	scheduleRepo repositories.PaymentScheduleRepository
}

func NewCreditService(creditRepo repositories.CreditRepository, scheduleRepo repositories.PaymentScheduleRepository) *CreditService {
	return &CreditService{
		creditRepo:   creditRepo,
		scheduleRepo: scheduleRepo,
	}
}

// CreateCredit оформляет кредит и создаёт график платежей (аннуитетный)
func (s *CreditService) CreateCredit(ctx context.Context, accountID string, principal float64, annualRate float64, termMonths int) (*models.Credit, error) {
	credit := &models.Credit{
		ID:         uuid.NewString(),
		AccountID:  accountID,
		Principal:  principal,
		Rate:       float32(annualRate),
		TermMonths: termMonths,
		CreatedAt:  time.Now(),
	}

	if err := s.creditRepo.Create(ctx, credit); err != nil {
		return nil, err
	}

	// Аннуитетная формула: ежемесячный платёж
	monthlyRate := annualRate / 12 / 100
	pow := math.Pow(1+monthlyRate, float64(termMonths))
	annuityCoef := (monthlyRate * pow) / (pow - 1)
	monthlyPayment := principal * annuityCoef

	var schedules []*models.PaymentSchedule
	for i := 0; i < termMonths; i++ {
		dueDate := time.Now().AddDate(0, i+1, 0)
		schedules = append(schedules, &models.PaymentSchedule{
			ID:       uuid.NewString(),
			CreditID: credit.ID,
			DueDate:  dueDate,
			Amount:   math.Round(monthlyPayment*100) / 100,
			Paid:     false,
		})
	}

	if err := s.scheduleRepo.CreateBatch(ctx, schedules); err != nil {
		return nil, err
	}

	return credit, nil
}

// GetPaymentSchedule возвращает график платежей по кредиту
func (s *CreditService) GetPaymentSchedule(ctx context.Context, creditID string) ([]*models.PaymentSchedule, error) {
	return s.scheduleRepo.ListByCredit(ctx, creditID)
}

// ProcessOverduePayments списывает автоматом платежи и начисляет штрафы
func (s *CreditService) ProcessOverduePayments(ctx context.Context) error {
	now := time.Now()

	// Получить все не оплаченные платежи с просроченным сроком
	schedules, err := s.scheduleRepo.ListOverdueUnpaid(ctx, now)
	if err != nil {
		return err
	}

	for _, sched := range schedules {
		// Получить соответствующий кредит
		credit, err := s.creditRepo.GetByID(ctx, sched.CreditID)
		if err != nil {
			continue
		}

		// Получить счет, с которого списывать деньги
		account, err := s.creditRepo.GetAccountByCreditID(ctx, credit.ID)
		if err != nil || account == nil {
			continue
		}

		// Если недостаточно средств — начисляем штрафы +10%
		if account.Balance < sched.Amount {
			penalty := sched.Amount * 0.10
			sched.Amount += penalty
			sched.PenaltyApplied = true
		} else {
			// Списываем сумму
			account.Balance -= sched.Amount
			// Обновляем баланс счета (через accountRepo, который нужно передать сюда)
			err = s.creditRepo.UpdateAccountBalance(ctx, account.ID, account.Balance)
			if err != nil {
				continue
			}
			sched.Paid = true
		}

		// Обновляем запись графика платежей
		err = s.scheduleRepo.UpdatePaidStatus(ctx, sched.ID, sched.Paid, sched.PenaltyApplied)
		if err != nil {
			continue
		}
	}

	return nil
}
