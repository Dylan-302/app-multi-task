package transaction

import (
	"errors"
	"time"
)

const (
	TypeDeposit  = "deposit"
	TypeWithdraw = "withdraw"
)

var (
	ErrInsufficientFunds = errors.New("insufficient funds")
	ErrInvalidAmount     = errors.New("invalid amount, must be greater than zero")
)

type Transaction struct {
	ID        string    `json:"id"`
	AccountID string    `json:"account_id"`
	Type      string    `json:"type"` // "deposit" | "withdraw"
	Amount    float64   `json:"amount"`
	CreatedAt time.Time `json:"created_at"`
}
