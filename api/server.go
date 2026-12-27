package api

import (
	"fmt"
	"net/http"
	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
	db "github.com/vaibhav4280/simplebank/db/sqlc"
	"github.com/vaibhav4280/simplebank/util"
	"github.com/vaibhav4280/simplebank/token"
)

// server serves the API endpoints for the application.
type Server struct {
	config util.Config
	store  db.Store
	tokenMaker token.Maker
	router *gin.Engine
}

// NewServer creates a new HTTP server and sets up routing for the API endpoints.
func NewServer(config util.Config,store db.Store) (*Server,error) {
	tokenMaker , err := token.NewPasetoMaker(config.TokenSymmetricKey)
	if err!= nil{
		return nil , fmt.Errorf("cannot creater token maker: %w",err)
	}
	server := &Server{
		config:config,
		tokenMaker: tokenMaker,
		store: store,
	}
	
	if v, ok := binding.Validator.Engine().(*validator.Validate); ok {	
		v.RegisterValidation("currency", validCurrency)
	}

	server.setupRouter()

	return server,nil
}

func (server *Server) setupRouter(){
	router := gin.Default()
		// add apiendpoints
	router.POST("/users", server.createUser)
	router.POST("/users/login", server.loginUser)
	router.POST("/tokens/renew_access",server.renewAccessToken)
	authRoutes := router.Group("/").Use(authMiddleware(server.tokenMaker))
	authRoutes.POST("/accounts", server.createAccount)
	authRoutes.GET("/accounts/:id", server.getAccount)
	authRoutes.GET("/accounts", server.listAccounts)
	authRoutes.POST("/transfers", server.createTransfer)
	bankerRoutes := router.Group("/banker").Use(authMiddleware(server.tokenMaker), bankerOnly(server.store))
	bankerRoutes.GET("/check", server.checkBanker)
	bankerRoutes.GET("/accounts", server.listAllAccounts)
	bankerRoutes.POST("/accounts/:id/deposit", server.deposit)
	bankerRoutes.POST("/accounts/:id/withdraw", server.withdraw)

	server.router = router
}

// start runs the HTTP server on the specified address.
func (server *Server) Start(address string) error {
	return server.router.Run(address)
}

func errorResponse(err error) gin.H {
	return gin.H{"error": err.Error()}
}

func (server *Server) Handler() http.Handler {
	return server.router
}
