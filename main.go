
package main

import (
	"context"
	"log"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/vaibhav4280/simplebank/api"
	db "github.com/vaibhav4280/simplebank/db/sqlc"
)

const dbSource = "postgresql://root:vaibhav%402024@localhost:5433/simple_bank?sslmode=disable"
const serverAddress = ":8080"

func main() {
	conn, err := pgxpool.New(context.Background(), dbSource)
	if err != nil {
		log.Fatal("cannot connect to db:", err)
	}
	defer conn.Close()

	store := db.NewStore(conn)

	server := api.NewServer(store)

	err = server.Start(serverAddress)
	if err != nil {
		log.Fatal("cannot start server:", err)
	}
}
