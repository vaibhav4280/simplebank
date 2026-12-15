package api

import (
	"github.com/gin-gonic/gin"
	db "github.com/vaibhav4280/simplebank/db/sqlc"
)

// server serves the API endpoints for the application.
type Server struct {
	store *db.Store
	router *gin.Engine
}


// NewServer creates a new HTTP server and sets up routing for the API endpoints.
func NewServer(store *db.Store) *Server {
	server := &Server{
		store: store,
	}
	router := gin.Default()

	// add apiendpoints

	router.POST("/accounts", server.createAccount)
	router.GET("/accounts/:id", server.getAccount)
	router.GET("/accounts", server.listAccounts)

	server.router = router

	return server
}

// start runs the HTTP server on the specified address.
func (server *Server) Start(address string) error {
	return server.router.Run(address)
}

func errorResponse(err error) gin.H {
	return gin.H{"error": err.Error()}
}