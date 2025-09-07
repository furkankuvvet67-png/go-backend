package models

import (
	"encoding/json"
	"errors"
	"time"
)

type TransactionStatus string

type TransactionRepository interface {
	Save(tx *Transaction) error
	FindByID(id int) (*Transaction, error)
}

// Transaction statuses
const (
	StatusPending = "pending"
	StatusSuccess = "success"
	StatusFailed  = "failed"
)

// Transaction represents a user transaction
type Transaction struct {
	ID             int        `json:"id"`
	FromUserID     int        `json:"from_user_id"`
	ToUserID       int        `json:"to_user_id"`
	Amount         float64    `json:"amount"`
	Currency       string     `json:"currency"`
	Type           string     `json:"type"` // "credit", "debit", "transfer"
	Status         string     `json:"status"`
	CreatedAt      time.Time  `json:"created_at"`
	ScheduledAt    *time.Time `json:"scheduled_at,omitempty"` // nil if not scheduled
	IdempotencyKey string     `json:"idempotency_key,omitempty"`
}

// Validation
func (t *Transaction) Validate() error {
	if t.Amount <= 0 {
		return errors.New("amount must be positive")
	}
	if t.Type != "credit" && t.Type != "debit" && t.Type != "transfer" {
		return errors.New("invalid transaction type")
	}
	return nil
}

// Helper methods
func (t *Transaction) Complete() {
	t.Status = StatusSuccess
}

func (t *Transaction) Fail() {
	t.Status = StatusFailed
}

// JSON marshaling
func (t *Transaction) MarshalJSON() ([]byte, error) {
	type Alias Transaction
	return json.Marshal(&struct{ *Alias }{Alias: (*Alias)(t)})
}
