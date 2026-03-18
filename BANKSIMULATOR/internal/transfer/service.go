package transfer

import (
	"errors"
	"sync"
	"time"

	"app/BANKSIMULATOR/internal/transaction"
	"github.com/google/uuid"
)

var (
	ErrSameAccount = errors.New("cannot transfer to the same account")
)

type Service interface {
	Transfer(req TransferRequest) (*TransferReceipt, error)
}

type service struct {
	txSvc transaction.Service
	mu    sync.Mutex
}

func NewService(txSvc transaction.Service) Service {
	return &service{
		txSvc: txSvc,
	}
}

// Transfer securely moves funds from one account to another, preventing race conditions
func (s *service) Transfer(req TransferRequest) (*TransferReceipt, error) {
	if req.FromAccountID == req.ToAccountID {
		return nil, ErrSameAccount
	}

	// Apply a global lock for simplicity in this simulator to avoid race conditions.
	// In a real-world scenario, you might use row-level DB locks (SELECT ... FOR UPDATE)
	// or fine-grained per-account mutexes.
	s.mu.Lock()
	defer s.mu.Unlock()

	// 1. Withdraw from source
	_, err := s.txSvc.Withdraw(req.FromAccountID, req.Amount)
	if err != nil {
		return nil, err
	}

	// 2. Deposit to destination
	// If this fails, we must rollback the withdrawal to ensure atomicity
	_, err = s.txSvc.Deposit(req.ToAccountID, req.Amount)
	if err != nil {
		// Rollback logic
		_, _ = s.txSvc.Deposit(req.FromAccountID, req.Amount)
		return nil, errors.New("transfer failed during deposit, funds returned: " + err.Error())
	}

	receipt := &TransferReceipt{
		ID:            uuid.New().String(),
		FromAccountID: req.FromAccountID,
		ToAccountID:   req.ToAccountID,
		Amount:        req.Amount,
		Timestamp:     time.Now(),
	}

	return receipt, nil
}
