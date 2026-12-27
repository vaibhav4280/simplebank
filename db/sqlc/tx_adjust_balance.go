package db

import "context"

type AdjustBalanceTxParams struct {
	AccountID int64
	Amount    int64 // + deposit, - withdraw
}

type AdjustBalanceTxResult struct {
	Account Accounts `json:"account"`
	Entry   Entries  `json:"entry"`
}

// AdjustBalanceTx updates the balance and writes the ledger entry atomically.
func (store *SQLStore) AdjustBalanceTx(ctx context.Context, arg AdjustBalanceTxParams) (AdjustBalanceTxResult, error) {
	var result AdjustBalanceTxResult

	err := store.execTx(ctx, func(q *Queries) error {
		var err error

		// locks the row; returns ErrNoRows if the account doesn't exist
		result.Account, err = q.AddAccountBalance(ctx, AddAccountBalanceParams{
			ID:     arg.AccountID,
			Amount: arg.Amount,
		})
		if err != nil {
			return err
		}
		if arg.Amount < 0 && result.Account.Balance < 0 {
			return ErrInsufficientFunds // rollback
		}

		result.Entry, err = q.CreateEntry(ctx, CreateEntryParams{
			AccountID: arg.AccountID,
			Amount:    arg.Amount,
		})
		return err
	})

	return result, err
}