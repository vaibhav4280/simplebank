package api

import (
	"errors"
	"net/http"
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	db "github.com/vaibhav4280/simplebank/db/sqlc"
	"github.com/vaibhav4280/simplebank/token"
)

type transferRequest struct {
	FromAccountID int64 `json:"from_account_id" binding:"required,min=1"`
	ToAccountID   int64 `json:"to_account_id" binding:"required,min=1"`
	Amount        int64 `json:"amount" binding:"required,gt=0"`
	Currency      string `json:"currency" binding:"required,currency"`
}

func (server *Server) createTransfer(ctx *gin.Context) {
	var req transferRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, errorResponse(err))
		return
	}
	

	fromAccount,valid := server.validAccountID(ctx,req.FromAccountID,req.Currency)
	if !valid {
		return
	}
	authPayload := ctx.MustGet(authorizationpayloadkey).(*token.Payload)
	if fromAccount.Owner != authPayload.Username{
		err := errors.New("from account does not belong to authenticated user")
		ctx.JSON(http.StatusUnauthorized,errorResponse(err))
		return
	}

	_,valid = server.validAccountID(ctx,req.ToAccountID,req.Currency)
	if !valid {
		return
	}

	// Create the transfer in the database
	arg := db.TransferTxParams{
		FromAccountID: req.FromAccountID,
		ToAccountID:   req.ToAccountID,
		Amount:          req.Amount,
		RequireFunds: true,
	}

	transfer, err := server.store.TransferTx(ctx, arg)
	if err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, db.ErrInsufficientFunds) {
			status = http.StatusBadRequest
		}
		ctx.JSON(status, errorResponse(err))
		return
	}

	ctx.JSON(http.StatusOK, transfer)
}

func (server *Server) validAccountID(ctx *gin.Context, accountID int64, currency string) (db.Accounts,bool) {
	account, err := server.store.GetAccount(ctx, accountID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			ctx.JSON(http.StatusNotFound, errorResponse(err))
			return account ,false
		}
		ctx.JSON(http.StatusInternalServerError, errorResponse(err))
		return account ,false
	}

	if account.Currency != currency {
		err := fmt.Errorf("account %d currency mismatch: expected %s, got %s", accountID, account.Currency, currency)
		ctx.JSON(http.StatusBadRequest, errorResponse(err))
		return account ,false
	}

	return account ,true
}