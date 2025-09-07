package services

import (
	"errors"
	"time"

	"go-backend/models"
	"go-backend/repository"

	"github.com/sony/gobreaker"
)

type TransactionService struct {
	repo *repository.InMemoryTransactionRepository
	cb   *gobreaker.CircuitBreaker
}

func NewTransactionService(repo *repository.InMemoryTransactionRepository, redisCache interface{}) *TransactionService {
	cb := gobreaker.NewCircuitBreaker(gobreaker.Settings{
		Name:        "TransactionServiceCB",
		MaxRequests: 5,
		Interval:    60 * time.Second,
		Timeout:     30 * time.Second,
		ReadyToTrip: func(counts gobreaker.Counts) bool {
			return counts.ConsecutiveFailures > 3
		},
	})

	return &TransactionService{
		repo: repo,
		cb:   cb,
	}
}

// ------------------ Transaction Methods with IdempotencyKey ------------------

func (s *TransactionService) Credit(userID int, amount float64, currency string, idempotencyKey string) (*models.Transaction, error) {
	return s.createTransaction(0, userID, amount, currency, "credit", idempotencyKey)
}

func (s *TransactionService) Debit(userID int, amount float64, currency string, idempotencyKey string) (*models.Transaction, error) {
	return s.createTransaction(userID, 0, amount, currency, "debit", idempotencyKey)
}

func (s *TransactionService) Transfer(fromID, toID int, amount float64, currency string, idempotencyKey string) (*models.Transaction, error) {
	return s.createTransaction(fromID, toID, amount, currency, "transfer", idempotencyKey)
}

func (s *TransactionService) ScheduleTransaction(fromID, toID int, amount float64, currency string, t time.Time, txType, idempotencyKey string) (*models.Transaction, error) {
	tx := &models.Transaction{
		FromUserID:     fromID,
		ToUserID:       toID,
		Amount:         amount,
		Currency:       currency,
		Type:           txType,
		Status:         models.StatusPending,
		CreatedAt:      time.Now(),
		ScheduledAt:    &t,
		IdempotencyKey: idempotencyKey,
	}

	// Check existing transaction for idempotency
	if idempotencyKey != "" {
		existing, _ := s.repo.FindByIdempotencyKey(idempotencyKey)
		if existing != nil {
			return existing, nil
		}
	}

	result, err := s.cb.Execute(func() (interface{}, error) {
		if amount <= 0 {
			return nil, errors.New("amount must be positive")
		}
		if err := s.repo.Save(tx); err != nil {
			return nil, err
		}
		return tx, nil
	})

	if err != nil {
		tx.Status = models.StatusFailed
		return tx, err
	}

	return result.(*models.Transaction), nil
}

// ------------------ Private helper to avoid duplication ------------------

func (s *TransactionService) createTransaction(fromID, toID int, amount float64, currency, txType, idempotencyKey string) (*models.Transaction, error) {
	tx := &models.Transaction{
		FromUserID:     fromID,
		ToUserID:       toID,
		Amount:         amount,
		Currency:       currency,
		Type:           txType,
		Status:         models.StatusSuccess,
		CreatedAt:      time.Now(),
		IdempotencyKey: idempotencyKey,
	}

	// Idempotency check
	if idempotencyKey != "" {
		existing, _ := s.repo.FindByIdempotencyKey(idempotencyKey)
		if existing != nil {
			return existing, nil
		}
	}

	result, err := s.cb.Execute(func() (interface{}, error) {
		if amount <= 0 {
			return nil, errors.New("amount must be positive")
		}
		if err := s.repo.Save(tx); err != nil {
			return nil, err
		}
		return tx, nil
	})

	if err != nil {
		tx.Status = models.StatusFailed
		return tx, err
	}

	return result.(*models.Transaction), nil
}

// ------------------ Get Methods ------------------

func (s *TransactionService) GetTransactionByID(id int) (*models.Transaction, error) {
	return s.repo.FindByID(id)
}

func (s *TransactionService) GetHistory() ([]*models.Transaction, error) {
	return s.repo.ListAll()
}

func (s *TransactionService) GetPendingScheduledTransactions() ([]*models.Transaction, error) {
	all, _ := s.repo.ListAll()
	pending := []*models.Transaction{}
	now := time.Now()

	for _, tx := range all {
		if tx.ScheduledAt != nil && tx.Status == models.StatusPending && tx.ScheduledAt.Before(now) {
			pending = append(pending, tx)
		}
	}
	return pending, nil
}

func (s *TransactionService) GetUserDailyTotal(userID int, day time.Time) float64 {
	all := s.repo.ListByUser(userID) // <- only one return value
	total := 0.0

	for _, tx := range all {
		if tx.CreatedAt.Year() == day.Year() &&
			tx.CreatedAt.Month() == day.Month() &&
			tx.CreatedAt.Day() == day.Day() {
			total += tx.Amount
		}
	}

	return total
}

func (s *TransactionService) IsUserBlacklisted(userID int) bool {
	return false
}
