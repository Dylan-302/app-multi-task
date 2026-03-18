package transaction

import (
	"database/sql"
)

type Repository interface {
	Create(tx *Transaction) error
	GetByAccountID(accountID string) ([]Transaction, error)
}

type sqliteRepo struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) Repository {
	return &sqliteRepo{db: db}
}

// Create inserts a new transaction record
func (r *sqliteRepo) Create(tx *Transaction) error {
	query := `INSERT INTO transactions (id, account_id, type, amount, created_at) VALUES (?, ?, ?, ?, ?)`
	_, err := r.db.Exec(query, tx.ID, tx.AccountID, tx.Type, tx.Amount, tx.CreatedAt)
	return err
}

// GetByAccountID retrieves the history of transactions for a specific account
func (r *sqliteRepo) GetByAccountID(accountID string) ([]Transaction, error) {
	query := `SELECT id, account_id, type, amount, created_at FROM transactions WHERE account_id = ? ORDER BY created_at DESC`
	rows, err := r.db.Query(query, accountID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var transactions []Transaction
	for rows.Next() {
		var tx Transaction
		if err := rows.Scan(&tx.ID, &tx.AccountID, &tx.Type, &tx.Amount, &tx.CreatedAt); err != nil {
			return nil, err
		}
		transactions = append(transactions, tx)
	}

	return transactions, nil
}
