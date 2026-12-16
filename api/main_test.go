package api

import (
	"os"
	"github.com/stretchr/testify/require"
	"time"
	db "github.com/vaibhav4280/simplebank/db/sqlc"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/vaibhav4280/simplebank/util"
	
)

func newTestServer(t* testing.T , store db.Store)*Server{
	config:= util.Config{
		TokenSymmetricKey: util.RandomString(32),
		AccessTokenDuration: time.Minute,
	}
	server,err := NewServer(config,store)
	require.NoError(t,err)
	return server
}

func TestMain(m *testing.M) {
	gin.SetMode(gin.TestMode)
	os.Exit(m.Run())
}
