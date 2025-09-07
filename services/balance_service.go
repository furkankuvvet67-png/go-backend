package services

import (
	"go-backend/models"
	"time"
)

type BalanceService struct {
	repo BalanceRepository
}

func NewBalanceService(repo BalanceRepository) *BalanceService {
	return &BalanceService{repo: repo}
}

func (s *BalanceService) GetCurrentBalance(userID int) (*models.Balance, error) {
	return s.repo.GetBalance(userID)
}

func (s *BalanceService) GetHistoricalBalances(userID int) ([]*models.Balance, error) {
	// in-memory repo has no historical data, return current only
	b, err := s.repo.GetBalance(userID)
	if err != nil {
		return nil, err
	}
	return []*models.Balance{b}, nil
}

func (s *BalanceService) GetBalanceAtTime(userID int, t time.Time) (*models.Balance, error) {
	// in-memory can't do time queries; return current
	return s.repo.GetBalance(userID)
}
