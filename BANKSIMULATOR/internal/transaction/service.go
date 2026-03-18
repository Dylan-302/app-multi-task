package transaction

import (
	"time"

	"app/BANKSIMULATOR/internal/account"
	"github.com/google/uuid"
)

type Service interface {
	Deposit(accountID string, amount float64) (*Transaction, error)
	Withdraw(accountID string, amount float64) (*Transaction, error)
	GetTransactions(accountID string) ([]Transaction, error)
}

type service struct {
	txRepo  Repository
	accRepo account.Repository
}

func NewService(txRepo Repository, accRepo account.Repository) Service {
	return &service{
		txRepo:  txRepo,
		accRepo: accRepo,
	}
}

func (s *service) Deposit(accountID string, amount float64) (*Transaction, error) {
	if amount <= 0 {
		return nil, ErrInvalidAmount
	}

	// Verify account exists
	_, err := s.accRepo.GetByID(accountID)
	if err != nil {
		return nil, err
	}

	// Update account balance
	if err := s.accRepo.UpdateBalance(accountID, amount); err != nil {
		return nil, err
	}

	// Record transaction
	tx := &Transaction{
		ID:        uuid.New().String(),
		AccountID: accountID,
		Type:      TypeDeposit,
		Amount:    amount,
		CreatedAt: time.Now(),
	}

	if err := s.txRepo.Create(tx); err != nil {
		// Ideally require a DB transaction, but keeping it simple as per requirements
		return nil, err
	}

	return tx, nil
}

func (s *service) Withdraw(accountID string, amount float64) (*Transaction, error) {
	if amount <= 0 {
		return nil, ErrInvalidAmount
	}

	// Verify account and funds
	acc, err := s.accRepo.GetByID(accountID)
	if err != nil {
		return nil, err
	}

	if acc.Balance < amount {
		return nil, ErrInsufficientFunds
	}

	// Update account balance
	if err := s.accRepo.UpdateBalance(accountID, -amount); err != nil {
		return nil, err
	}

	// Record transaction
	tx := &Transaction{
		ID:        uuid.New().String(),
		AccountID: accountID,
		Type:      TypeWithdraw,
		Amount:    amount,
		CreatedAt: time.Now(),
	}

	if err := s.txRepo.Create(tx); err != nil {
		return nil, err
	}

	return tx, nil
}

func (s *service) GetTransactions(accountID string) ([]Transaction, error) {
	// Verify account exists first
	if _, err := s.accRepo.GetByID(accountID); err != nil {
		return nil, err
	}
	return s.txRepo.GetByAccountID(accountID)
}
