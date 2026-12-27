package api

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	db "github.com/vaibhav4280/simplebank/db/sqlc"
	"github.com/vaibhav4280/simplebank/token"
	"github.com/vaibhav4280/simplebank/util"
)

// bankerOnly checks the role in the DB, not the one frozen in the token.
func bankerOnly(store db.Store) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		payload := ctx.MustGet(authorizationpayloadkey).(*token.Payload)
		user, err := store.GetUser(ctx, payload.Username)
		if err != nil {
			ctx.AbortWithStatusJSON(http.StatusInternalServerError, errorResponse(err))
			return
		}
		if user.Role != util.BankerRole {
			ctx.AbortWithStatusJSON(http.StatusForbidden, errorResponse(errors.New("banker access required")))
			return
		}
		ctx.Next()
	}
}

func (server *Server) checkBanker(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{"banker": true})
}

type listAllAccountsRequest struct {
	AfterID int64 `form:"after_id" binding:"min=0"`
	Limit   int32 `form:"limit" binding:"required,min=5,max=50"`
}

func (server *Server) listAllAccounts(ctx *gin.Context) {
	var req listAllAccountsRequest
	if err := ctx.ShouldBindQuery(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, errorResponse(err))
		return
	}

	accounts, err := server.store.ListAllAccounts(ctx, db.ListAllAccountsParams{
		AfterID:   req.AfterID,
		PageLimit: req.Limit,
	})
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, errorResponse(err))
		return
	}
	ctx.JSON(http.StatusOK, accounts)
}

type accountURI struct {
	ID int64 `uri:"id" binding:"required,min=1"`
}

type amountRequest struct {
	Amount int64 `json:"amount" binding:"required,gt=0,max=100000000000"`
}

func (server *Server) deposit(ctx *gin.Context)  { server.adjustBalance(ctx, 1) }
func (server *Server) withdraw(ctx *gin.Context) { server.adjustBalance(ctx, -1) }

func (server *Server) adjustBalance(ctx *gin.Context, sign int64) {
	var uri accountURI
	if err := ctx.ShouldBindUri(&uri); err != nil {
		ctx.JSON(http.StatusBadRequest, errorResponse(err))
		return
	}
	var req amountRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, errorResponse(err))
		return
	}

	result, err := server.store.AdjustBalanceTx(ctx, db.AdjustBalanceTxParams{
		AccountID: uri.ID,
		Amount:    sign * req.Amount,
	})
	if err != nil {
		status := http.StatusInternalServerError
		switch {
		case errors.Is(err, pgx.ErrNoRows):
			status = http.StatusNotFound
		case errors.Is(err, db.ErrInsufficientFunds):
			status = http.StatusBadRequest
		}
		ctx.JSON(status, errorResponse(err))
		return
	}
	ctx.JSON(http.StatusOK, result)
}