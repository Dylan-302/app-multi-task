package account

import (
	"database/sql"
	"errors"
)

type Repository interface {
	Create(acc *Account) error
	GetAll() ([]Account, error)
	GetByID(id string) (*Account, error)
	UpdateBalance(id string, amount float64) error
}

type sqliteRepo struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) Repository {
	return &sqliteRepo{db: db}
}

// Create inserts a new account into the database
func (r *sqliteRepo) Create(acc *Account) error {
	query := `INSERT INTO accounts (id, owner, type, balance, created_at) VALUES (?, ?, ?, ?, ?)`
	_, err := r.db.Exec(query, acc.ID, acc.Owner, acc.Type, acc.Balance, acc.CreatedAt)
	return err
}

// GetAll retrieves all accounts from the database
func (r *sqliteRepo) GetAll() ([]Account, error) {
	query := `SELECT id, owner, type, balance, created_at FROM accounts ORDER BY created_at DESC`
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var accounts []Account
	for rows.Next() {
		var a Account
		if err := rows.Scan(&a.ID, &a.Owner, &a.Type, &a.Balance, &a.CreatedAt); err != nil {
			return nil, err
		}
		accounts = append(accounts, a)
	}
	return accounts, nil
}

// GetByID retrieves a single account by its ID
func (r *sqliteRepo) GetByID(id string) (*Account, error) {
	var a Account
	query := `SELECT id, owner, type, balance, created_at FROM accounts WHERE id = ?`
	err := r.db.QueryRow(query, id).Scan(&a.ID, &a.Owner, &a.Type, &a.Balance, &a.CreatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrAccountNotFound
		}
		return nil, err
	}
	return &a, nil
}

// UpdateBalance adds the specified amount to the account's balance (can be negative for withdrawals)
func (r *sqliteRepo) UpdateBalance(id string, amount float64) error {
	query := `UPDATE accounts SET balance = balance + ? WHERE id = ?`
	res, err := r.db.Exec(query, amount, id)
	if err != nil {
		return err
	}
	
	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return ErrAccountNotFound
	}

	return nil
}
