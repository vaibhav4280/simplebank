package db

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Store interface {
	Querier
	TransferTx(ctx context.Context, arg TransferTxParams) (TransferTxResult, error)
	CreateUserTx(ctx context.Context, arg CreateUserTxParams) (CreateUserTxResult, error) 
	VerifyEmailTx(ctx context.Context, arg VerifyEmailTxParams) (VerifyEmailTxResult, error) 
	AdjustBalanceTx(ctx context.Context, arg AdjustBalanceTxParams) (AdjustBalanceTxResult, error)
}

// SQLStore provides all functions to execute database queries and transactions.
type SQLStore struct {
	*Queries
	db *pgxpool.Pool
}

// NewStore creates a new Store.
func NewStore(db *pgxpool.Pool) Store {
	if db == nil {
		panic("NewStore received a nil database pool")
	}

	return &SQLStore{
		db:      db,
		Queries: New(db),
	}
}

// execTx executes a function within a database transaction.
func (store *SQLStore) execTx(
	ctx context.Context,
	fn func(*Queries) error,
) error {
	if store == nil || store.db == nil {
		return fmt.Errorf("database store or connection pool is nil")
	}

	tx, err := store.db.Begin(ctx)
	if err != nil {
		return err
	}

	defer tx.Rollback(ctx)

	q := New(tx)

	err = fn(q)
	if err != nil {
		return err
	}

	return tx.Commit(ctx)
}

