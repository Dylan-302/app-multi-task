package account

import (
	"time"

	"github.com/google/uuid"
)

type Service interface {
	CreateAccount(owner, accType string) (*Account, error)
	GetAccounts() ([]Account, error)
	GetAccount(id string) (*Account, error)
}

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo: repo}
}

// CreateAccount validates input and generates a new account
func (s *service) CreateAccount(owner, accType string) (*Account, error) {
	if accType != TypeSavings && accType != TypeChecking {
		return nil, ErrInvalidType
	}

	acc := &Account{
		ID:        uuid.New().String(),
		Owner:     owner,
		Type:      accType,
		Balance:   0.0,
		CreatedAt: time.Now(),
	}

	if err := s.repo.Create(acc); err != nil {
		return nil, err
	}

	return acc, nil
}

// GetAccounts triggers the retrieval of all accounts
func (s *service) GetAccounts() ([]Account, error) {
	return s.repo.GetAll()
}

// GetAccount triggers the retrieval of an account by ID
func (s *service) GetAccount(id string) (*Account, error) {
	return s.repo.GetByID(id)
}
