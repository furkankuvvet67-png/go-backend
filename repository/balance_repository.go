package repository

import (
	"errors"
	"sync"

	"go-backend/models"
)

type InMemoryBalanceRepository struct {
	mu       sync.RWMutex
	balances map[int]*models.Balance
}

func NewInMemoryBalanceRepository() *InMemoryBalanceRepository {
	return &InMemoryBalanceRepository{
		balances: make(map[int]*models.Balance),
	}
}

func (r *InMemoryBalanceRepository) GetBalance(userID int) (*models.Balance, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	b, ok := r.balances[userID]
	if !ok {
		return nil, errors.New("balance not found")
	}
	return b, nil
}

func (r *InMemoryBalanceRepository) Save(balance *models.Balance) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.balances[balance.UserID] = balance
	return nil
}
