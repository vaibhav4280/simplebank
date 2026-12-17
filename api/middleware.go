
package api

import (
    "net/http"
    "strings"

    "github.com/gin-gonic/gin"
    "github.com/pkg/errors"
    "github.com/vaibhav4280/simplebank/token"
)

const (
    AuthronizationHeaderKey = "authorization"
    authorizationTypeBearer = "bearer"
    authorizationpayloadkey = "authorization_payload"
)

func authMiddleware(tokenMaker token.Maker) gin.HandlerFunc {
    return func(ctx *gin.Context) {
        authorizationHeader := ctx.GetHeader(AuthronizationHeaderKey)

        if authorizationHeader == "" {
            err := errors.New("authorization header is missing")
            ctx.AbortWithStatusJSON(http.StatusUnauthorized, errorResponse(err))
            return
        }

        fields := strings.Fields(authorizationHeader)

        if len(fields) != 2 {
            err := errors.New("authorization header must be in format 'Bearer <token>'")
            ctx.AbortWithStatusJSON(http.StatusUnauthorized, errorResponse(err))
            return
        }

        authorizationType := strings.ToLower(fields[0])

        if authorizationType != authorizationTypeBearer {
            err := errors.New("unsupported authorization type")
            ctx.AbortWithStatusJSON(http.StatusUnauthorized, errorResponse(err))
            return
        }

        accessToken := fields[1]

        payload, err := tokenMaker.VerifyToken(accessToken)
        if err != nil {
            ctx.AbortWithStatusJSON(http.StatusUnauthorized, errorResponse(err))
            return
        }

        ctx.Set(authorizationpayloadkey, payload)

        ctx.Next()
    }
}
