package db

import (
	"context"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestTransferTx(t *testing.T) {
	require.NotNil(t, testDB, "testDB must be initialized")

	store := NewStore(testDB)

	require.NotNil(t, store)
	require.NotNil(t, store.db)

	account1 := createRandomAccount(t)
	account2 := createRandomAccount(t)

	fmt.Println(">> before:", account1.Balance, account2.Balance)

	// Run concurrent transfer transactions.
	n := 5
	amount := int64(10)

	// Store each transaction's result and error together.
	type txResult struct {
		result TransferTxResult
		err    error
	}

	results := make(chan txResult, n)

	for i := 0; i < n; i++ {
		go func() {
			result, err := store.TransferTx(
				context.Background(),
				TransferTxParams{
					FromAccountID: account1.ID,
					ToAccountID:   account2.ID,
					Amount:        amount,
				},
			)

			results <- txResult{
				result: result,
				err:    err,
			}
		}()
	}

	existed := make(map[int]bool)

	// Check results of concurrent transactions.
	for i := 0; i < n; i++ {
		res := <-results

		require.NoError(t, res.err)

		result := res.result
		require.NotEmpty(t, result)

		// Check transfer.
		transfer := result.Transfer

		require.NotEmpty(t, transfer)
		require.Equal(t, account1.ID, transfer.FromAccountID)
		require.Equal(t, account2.ID, transfer.ToAccountID)
		require.Equal(t, amount, transfer.Amount)
		require.NotZero(t, transfer.ID)
		require.NotZero(t, transfer.CreatedAt)

		_, err := store.GetTransfer(context.Background(), transfer.ID)
		require.NoError(t, err)

		// Check debit entry.
		fromEntry := result.FromEntry

		require.NotEmpty(t, fromEntry)
		require.Equal(t, account1.ID, fromEntry.AccountID)
		require.Equal(t, -amount, fromEntry.Amount)
		require.NotZero(t, fromEntry.ID)
		require.NotZero(t, fromEntry.CreatedAt)

		// Check credit entry.
		toEntry := result.ToEntry

		require.NotEmpty(t, toEntry)
		require.Equal(t, account2.ID, toEntry.AccountID)
		require.Equal(t, amount, toEntry.Amount)
		require.NotZero(t, toEntry.ID)
		require.NotZero(t, toEntry.CreatedAt)

		_, err = store.GetEntry(context.Background(), fromEntry.ID)
		require.NoError(t, err)

		_, err = store.GetEntry(context.Background(), toEntry.ID)
		require.NoError(t, err)

		// Check accounts.
		fromAccount := result.FromAccount

		require.NotEmpty(t, fromAccount)
		require.Equal(t, account1.ID, fromAccount.ID)

		toAccount := result.ToAccount

		require.NotEmpty(t, toAccount)
		require.Equal(t, account2.ID, toAccount.ID)

		// Check account balance differences.
		fmt.Println(">> tx:", fromAccount.Balance, toAccount.Balance)

		diff1 := account1.Balance - fromAccount.Balance
		diff2 := toAccount.Balance - account2.Balance

		require.Equal(t, diff1, diff2)
		require.True(t, diff1 > 0)
		require.Equal(t, int64(0), diff1%amount)

		k := int(diff1 / amount)

		require.True(t, k >= 1 && k <= n)
		require.NotContains(t, existed, k)

		existed[k] = true
	}

	// Check final updated balances.
	updatedAccount1, err := store.GetAccount(
		context.Background(),
		account1.ID,
	)
	require.NoError(t, err)

	updatedAccount2, err := store.GetAccount(
		context.Background(),
		account2.ID,
	)
	require.NoError(t, err)

	fmt.Println(">> after:", updatedAccount1.Balance, updatedAccount2.Balance)

	require.Equal(
		t,
		account1.Balance-int64(n)*amount,
		updatedAccount1.Balance,
	)

	require.Equal(
		t,
		account2.Balance+int64(n)*amount,
		updatedAccount2.Balance,
	)
}

func TestTransferTxDeadlock(t *testing.T) {
	require.NotNil(t, testDB, "testDB must be initialized")

	store := NewStore(testDB)

	require.NotNil(t, store)
	require.NotNil(t, store.db)

	account1 := createRandomAccount(t)
	account2 := createRandomAccount(t)

	fmt.Println(">> before:", account1.Balance, account2.Balance)

	// Run concurrent transfer transactions.
	n := 10
	amount := int64(10)

	// Store each transaction's  error
	errChan := make(chan error, n)

	for i := 0; i < n; i++ {
		fromAccountID := account1.ID
		toAccountID := account2.ID

		if i%2 == 1 {
			fromAccountID = account2.ID
			toAccountID = account1.ID
		}

		go func() {
			_, txErr := store.TransferTx(
				context.Background(),
				TransferTxParams{
					FromAccountID: fromAccountID,
					ToAccountID:   toAccountID,
					Amount:        amount,
				},
			)

			errChan <- txErr
		}()
	}

	for i := 0; i < n; i++ {
		txErr := <-errChan
		require.NoError(t, txErr)
	}

	// Check final updated balances.
	updatedAccount1, err := store.GetAccount(
		context.Background(),
		account1.ID,
	)
	require.NoError(t, err)

	updatedAccount2, err := store.GetAccount(
		context.Background(),
		account2.ID,
	)
	require.NoError(t, err)

	fmt.Println(">> after:", updatedAccount1.Balance, updatedAccount2.Balance)

	require.Equal(
		t,
		account1.Balance,
		updatedAccount1.Balance,
	)

	require.Equal(
		t,
		account2.Balance,
		updatedAccount2.Balance,
	)
}
