package account

import (
	"errors"
	"time"
)

const (
	TypeSavings  = "savings"
	TypeChecking = "checking"
)

var (
	ErrAccountNotFound = errors.New("account not found")
	ErrInvalidType     = errors.New("invalid account type, must be 'savings' or 'checking'")
)

type Account struct {
	ID        string    `json:"id"`
	Owner     string    `json:"owner"`
	Type      string    `json:"type"` // "savings" | "checking"
	Balance   float64   `json:"balance"`
	CreatedAt time.Time `json:"created_at"`
}
