package events

import "time"

type EventType string

const (
	EventCredit   EventType = "CREDIT"
	EventDebit    EventType = "DEBIT"
	EventTransfer EventType = "TRANSFER"
)

type Event struct {
	ID        int64
	UserID    int
	ToUserID  int // for transfers
	Type      EventType
	Amount    float64
	Timestamp time.Time
}
