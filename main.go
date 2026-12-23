package main

import (
	"context"
	"log"
	"net"
	"net/http"
	"os"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rakyll/statik/fs"
	"github.com/rs/zerolog"
	"github.com/vaibhav4280/simplebank/api"
	db "github.com/vaibhav4280/simplebank/db/sqlc"
	_ "github.com/vaibhav4280/simplebank/doc/statik"
	"github.com/vaibhav4280/simplebank/gapi"
	"github.com/vaibhav4280/simplebank/pb"
	"github.com/vaibhav4280/simplebank/util"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
	"google.golang.org/protobuf/encoding/protojson"
	zerologlog "github.com/rs/zerolog/log"
)


func main() {
	config, err := util.LoadConfig(".")
	if err != nil {
		log.Fatal("cannot load config:", err)
	}

	if config.ENVIRONMENT == "development" {
		zerologlog.Logger = zerologlog.Output(
			zerolog.ConsoleWriter{Out: os.Stderr},
		)
	}

	dbSource := config.DBSource
	conn, err := pgxpool.New(context.Background(), dbSource)
	if err != nil {
		log.Fatal("cannot connect to db:", err)
	}
	defer conn.Close()

	store := db.NewStore(conn)
	go runGatewayServer(*config,store)
	runGrpcServer(*config,store)
	
}

func runGatewayServer(config util.Config,store db.Store) {
	server, err := gapi.NewServer(config, store)
	if err != nil {
		log.Fatal("cannot create server",err)
	}

	jsonOption := runtime.WithMarshalerOption(runtime.MIMEWildcard, &runtime.JSONPb{
		MarshalOptions: protojson.MarshalOptions{
			UseProtoNames: true,
		},
		UnmarshalOptions: protojson.UnmarshalOptions{
			DiscardUnknown: true,
		},
	})

	grpcMux := runtime.NewServeMux(jsonOption)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	err = pb.RegisterSimpleBankHandlerServer(ctx, grpcMux, server)
	if err != nil {
		log.Fatal("cannot register handler server",err)
	}

	mux := http.NewServeMux()
	mux.Handle("/", grpcMux)

	statikFS , err := fs.New()
	if err!=nil {
		log.Fatal("cannot create statik file system",err)
	}
	swaggerHandler := http.StripPrefix("/swagger/",http.FileServer(statikFS))

	mux.Handle("/swagger/",swaggerHandler)

	listener, err := net.Listen("tcp", config.HTTPServerAddress)
	if err != nil {
		log.Fatal("cannot create listener",err)
	}

	log.Printf("start HTTP gateway server at %s", listener.Addr().String())
	handler := gapi.HttpLogger(mux)
	err = http.Serve(listener, handler)
	if err != nil {
		log.Fatal("cannot start HTTP gateway server",err)
	}
}


func runGrpcServer(config util.Config , store db.Store){
	server,err := gapi.NewServer(config,store)
	if err!=nil{
		log.Fatal("cannot create server :",err)
	}
	grpcLogger:=grpc.UnaryInterceptor(gapi.GrpcLogger)
	grpcServer := grpc.NewServer(grpcLogger)
	pb.RegisterSimpleBankServer(grpcServer,server)
	reflection.Register(grpcServer)
	listener , err :=net.Listen("tcp",config.GRPCServerAddress)
	if err!=nil{
		log.Fatal("cannot create listner")
	}
	log.Printf("start gRPC server at %s",listener.Addr().String())
	err = grpcServer.Serve(listener)

}

func runGinServer(config util.Config , store db.Store){
	server,err := api.NewServer(config,store)
	if err!=nil{
		log.Fatal("cannot create server")
	}
	serverAddress := config.HTTPServerAddress
	err = server.Start(serverAddress)
	if err != nil {
		log.Fatal("cannot start server:", err)
	}
}