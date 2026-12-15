package db

import (
	"context"
	"log"
	"os"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/vaibhav4280/simplebank/util"
)

var testQueris *Queries
var testDB *pgxpool.Pool

const dbSource = "postgresql://root:vaibhav%402024@localhost:5433/simple_bank?sslmode=disable"

func TestMain(m *testing.M) {
	// this is because the test file is in db/sqlc folder and the config file is in the root folder of the project. So we need to go two levels up to reach the root folder.
	config, errs := util.LoadConfig("../..")
	if errs != nil {
		log.Fatal("cannot load config:", errs)
	}

	dbSource := config.DBSource
	var err error

	// Initialize database connection pool.
	testDB, err = pgxpool.New(context.Background(), dbSource)
	if err != nil {
		log.Fatal("cannot connect to db:", err)
	}

	// Verify database connection.
	if err := testDB.Ping(context.Background()); err != nil {
		log.Fatal("cannot ping db:", err)
	}

	// Initialize sqlc queries.
	testQueris = New(testDB)

	// Run tests.
	code := m.Run()

	// Close database connection pool.
	testDB.Close()

	os.Exit(code)
}
