package aggregate

import (
	"fmt"
)

// EventType represents the type of an event
type EventType string

const (
	CreditMade   EventType = "CreditMade"
	DebitMade    EventType = "DebitMade"
	TransferMade EventType = "TransferMade"
)

// Event represents a single transaction event
type Event struct {
	Type    EventType
	Payload map[string]interface{}
}

// RebuildBalances calculates user balances from a slice of events
func RebuildBalances(events []Event) map[int]float64 {
	balances := map[int]float64{}

	for _, e := range events {
		switch e.Type {
		case CreditMade:
			userID := e.Payload["user_id"].(int)
			amount := e.Payload["amount"].(float64)
			balances[userID] += amount

		case DebitMade:
			userID := e.Payload["user_id"].(int)
			amount := e.Payload["amount"].(float64)
			balances[userID] -= amount

		case TransferMade:
			from := e.Payload["from_user_id"].(int)
			to := e.Payload["to_user_id"].(int)
			amount := e.Payload["amount"].(float64)
			balances[from] -= amount
			balances[to] += amount

		default:
			fmt.Printf("Unknown event type: %s\n", e.Type)
		}
	}

	return balances
}
