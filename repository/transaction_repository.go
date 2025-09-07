package repository

import (
	"errors"
	"go-backend/models"
	"sync"
)

// InMemoryTransactionRepository is a thread-safe in-memory storage for transactions
type InMemoryTransactionRepository struct {
	mu           sync.RWMutex
	transactions map[int]*models.Transaction
	nextID       int
}

// NewInMemoryTransactionRepository constructor
func NewInMemoryTransactionRepository() *InMemoryTransactionRepository {
	return &InMemoryTransactionRepository{
		transactions: make(map[int]*models.Transaction),
		nextID:       1,
	}
}

// Save inserts a new transaction
func (r *InMemoryTransactionRepository) Save(tx *models.Transaction) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	// Assign ID if new
	if tx.ID == 0 {
		tx.ID = r.nextID
		r.nextID++
	}

	r.transactions[tx.ID] = tx
	return nil
}

// FindByID returns a transaction by ID
func (r *InMemoryTransactionRepository) FindByID(id int) (*models.Transaction, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	tx, exists := r.transactions[id]
	if !exists {
		return nil, errors.New("transaction not found")
	}
	return tx, nil
}

// FindByIdempotencyKey returns a transaction by idempotency key
func (r *InMemoryTransactionRepository) FindByIdempotencyKey(key string) (*models.Transaction, error) {
	if key == "" {
		return nil, nil
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	for _, tx := range r.transactions {
		if tx.IdempotencyKey == key {
			return tx, nil
		}
	}

	return nil, nil
}

// ListAll returns all transactions
func (r *InMemoryTransactionRepository) ListAll() ([]*models.Transaction, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	list := make([]*models.Transaction, 0, len(r.transactions))
	for _, tx := range r.transactions {
		list = append(list, tx)
	}
	return list, nil
}

// ListByUser returns all transactions for a given user
func (r *InMemoryTransactionRepository) ListByUser(userID int) []*models.Transaction {
	r.mu.RLock()
	defer r.mu.RUnlock()

	list := []*models.Transaction{}
	for _, tx := range r.transactions {
		if tx.FromUserID == userID || tx.ToUserID == userID {
			list = append(list, tx)
		}
	}
	return list
}

// GetAllTransactions returns all stored transactions
func (r *InMemoryTransactionRepository) GetAllTransactions() []*models.Transaction {
	r.mu.RLock()
	defer r.mu.RUnlock()

	all := make([]*models.Transaction, 0, len(r.transactions))
	for _, tx := range r.transactions {
		all = append(all, tx)
	}
	return all
}
