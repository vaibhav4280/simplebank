
package api

import (
    "net/http"
    "time"

    "github.com/gin-gonic/gin"
    "github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"errors"

    db "github.com/vaibhav4280/simplebank/db/sqlc"
    "github.com/vaibhav4280/simplebank/util"
	"github.com/google/uuid"

)

type createUserRequest struct {
	Username string `json:"username" binding:"required,alphanum"`
	Password string `json:"password" binding:"required,min=6"`
	FullName string `json:"full_name" binding:"required"`
	Email    string `json:"email" binding:"required,email"`
}

type userResponse struct {
	Username          string    `json:"username"`
	FullName          string    `json:"full_name"`
	Email             string    `json:"email"`
	PasswordChangedAt time.Time `json:"password_changed_at"`
	CreatedAt         time.Time `json:"created_at"`
}

func newUserResponse (user db.Users) userResponse{
	return userResponse{
		Username:       user.Username,
		FullName:       user.FullName,
		Email:          user.Email,
		PasswordChangedAt: user.PasswordChangedAt,
		CreatedAt:      user.CreatedAt,
	}
	
}

func (server *Server) createUser(ctx *gin.Context) {
	var req createUserRequest

	// 1. Validate request
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, errorResponse(err))
		return
	}

	// 2. Hash password
	hashedPassword, err := util.HashPassword(req.Password)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, errorResponse(err))
		return
	}

	// 3. Prepare database parameters
	arg := db.CreateUserParams{
		Username:       req.Username,
		HashedPassword: hashedPassword,
		FullName:       req.FullName,
		Email:          req.Email,
	}

	// 4. Insert user into database
	user, err := server.store.CreateUser(ctx, arg)
	if err != nil {

		// Handle PostgreSQL constraint violations
		if pqErr, ok := err.(*pgconn.PgError); ok {
			switch pqErr.Code {
			case "23505": // Unique violation
				ctx.JSON(http.StatusForbidden, errorResponse(err))
				return
			}
		}

		ctx.JSON(http.StatusInternalServerError, errorResponse(err))
		return
	}

	rsp:=newUserResponse(user)
	// 5. Return response
	ctx.JSON(http.StatusOK, rsp)
}

type loginUserRequest struct {
	Username string `json:"username" binding:"required,alphanum"`
	Password string `json:"password" binding:"required,min=6"`
}

type loginUserResponse struct {
	SessionID uuid.UUID `json:"session_id"`
	AccessToken           string       `json:"access_token"`
	AccessTokenExpiresAt  time.Time    `json:"access_token_expires_at"`
	RefreshToken          string       `json:"refresh_token"`
	RefreshTokenExpiresAt time.Time    `json:"refresh_token_expires_at"`
	User                  userResponse `json:"user"`
}

func (server *Server) loginUser(ctx *gin.Context) {
	var req loginUserRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, errorResponse(err))
		return
	}

	user, err := server.store.GetUser(ctx, req.Username)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			ctx.JSON(http.StatusNotFound, errorResponse(err))
			return
		}
		ctx.JSON(http.StatusInternalServerError, errorResponse(err))
		return
	}

	err = util.CheckPassword(req.Password, user.HashedPassword)
	if err != nil {
		ctx.JSON(http.StatusUnauthorized, errorResponse(err))
		return
	}

	if !user.IsEmailVerified {
		ctx.JSON(http.StatusForbidden, errorResponse(errors.New("email not verified")))
		return
	}

	accessToken,accessPayload,err := server.tokenMaker.CreateToken(
		user.Username,
		user.Role,
		server.config.AccessTokenDuration,
	)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, errorResponse(err))
		return
	}

	refreshToken , refreshPayload,err := server.tokenMaker.CreateToken(
		user.Username,
		user.Role,
		server.config.RefreshTokenDuration,
	)

	if err != nil {
		ctx.JSON(http.StatusInternalServerError, errorResponse(err))
		return
	}

	session,err:=server.store.CreateSession(ctx,db.CreateSessionParams{
		ID:refreshPayload.ID,
		Username  :  user.Username ,
		RefreshToken:refreshToken, 
		UserAgent    :ctx.Request.UserAgent(),
		ClientIp     :ctx.ClientIP(),
		IsBlocked    :false,
		ExpiresAt    :refreshPayload.ExpiredAt,
	})
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, errorResponse(err))
		return
	}
	
	rsp := loginUserResponse{
	SessionID:             session.ID,
	AccessToken:           accessToken,
	AccessTokenExpiresAt:  accessPayload.ExpiredAt,
	RefreshToken:          refreshToken,
	RefreshTokenExpiresAt: refreshPayload.ExpiredAt,
	User:                  newUserResponse(user),
}
	ctx.JSON(http.StatusOK, rsp)
}