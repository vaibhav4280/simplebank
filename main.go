package main

import (
	"context"
	"errors"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"github.com/rs/cors"
	"github.com/hibiken/asynq"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rakyll/statik/fs"
	"crypto/tls"
	"github.com/rs/zerolog"
	zerologlog "github.com/rs/zerolog/log"
	"github.com/vaibhav4280/simplebank/api"
	db "github.com/vaibhav4280/simplebank/db/sqlc"
	_ "github.com/vaibhav4280/simplebank/doc/statik"
	"github.com/vaibhav4280/simplebank/gapi"
	"github.com/vaibhav4280/simplebank/mail"
	"github.com/vaibhav4280/simplebank/pb"
	"github.com/vaibhav4280/simplebank/util"
	"github.com/vaibhav4280/simplebank/worker"
	"golang.org/x/sync/errgroup"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
	"google.golang.org/protobuf/encoding/protojson"
)

var interruptSignals = []os.Signal{
	os.Interrupt,
	syscall.SIGTERM,
	syscall.SIGINT,
}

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
	ctx, stop := signal.NotifyContext(context.Background(), interruptSignals...)
	defer stop()

	dbSource := config.DBSource
	conn, err := pgxpool.New(ctx, dbSource)
	if err != nil {
		log.Fatal("cannot connect to db:", err)
	}
	defer conn.Close()

	store := db.NewStore(conn)
	var redisOpt asynq.RedisConnOpt = asynq.RedisClientOpt{Addr: config.RedisAddress}
	if config.RedisTLS {
		redisOpt = asynq.RedisClusterClientOpt{
			Addrs:     []string{config.RedisAddress},
			TLSConfig: &tls.Config{},
		}
	}
	waitGroup, ctx := errgroup.WithContext(ctx)
	taskDistributor := worker.NewRedisTaskDistributor(redisOpt)
	runTaskProcessor(ctx,waitGroup,*config,redisOpt,store)
	runGatewayServer(ctx,waitGroup,*config,store,taskDistributor)
	runGrpcServer(ctx,waitGroup,*config,store,taskDistributor)
	err = waitGroup.Wait()
	if err !=nil{
		log.Fatal("error from wait group",err)
	}
}

func runTaskProcessor(
    ctx context.Context,
    waitGroup *errgroup.Group,
    config util.Config,
    redisOpt asynq.RedisConnOpt,
    store db.Store,
) {
    mailer := mail.NewGmailSender(
        config.EmailSenderName,
        config.EmailSenderAddress,
        config.EmailSenderPassword,
    )

    taskProcessor := worker.NewRedisTaskProcessor(redisOpt, store, mailer, config.FrontendURL)

    zerologlog.Info().Msg("start task processor")

    err := taskProcessor.Start()
    if err != nil {
        zerologlog.Fatal().Err(err).Msg("failed to start task processor")
    }

    waitGroup.Go(func() error {
        <-ctx.Done()

        zerologlog.Info().Msg("graceful shutdown task processor")

        taskProcessor.Shutdown()

        zerologlog.Info().Msg("task processor is stopped")

        return nil
    })
}

func runGatewayServer(ctx context.Context,waitGroup *errgroup.Group,config util.Config,store db.Store,taskDistributor worker.TaskDistributor) {
	server, err := gapi.NewServer(config, store,taskDistributor)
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
	

	err = pb.RegisterSimpleBankHandlerServer(ctx, grpcMux, server)
	if err != nil {
		log.Fatal("cannot register handler server",err)
	}

	mux := http.NewServeMux()
	mux.Handle("/", grpcMux)
	mux.Handle("/app/", http.StripPrefix("/app/", http.FileServer(http.Dir("./frontend"))))
	bankServer, err := api.NewServer(config, store)
	if err != nil {
		log.Fatal("cannot create bank server", err)
	}
	mux.Handle("/bank/", http.StripPrefix("/bank", bankServer.Handler()))

	statikFS , err := fs.New()
	if err!=nil {
		log.Fatal("cannot create statik file system",err)
	}
	swaggerHandler := http.StripPrefix("/swagger/",http.FileServer(statikFS))

	mux.Handle("/swagger/",swaggerHandler)

	c := cors.New(cors.Options{
		AllowedOrigins: config.AllowedOrigins,                      
		AllowedMethods: []string{
			http.MethodHead,
			http.MethodOptions,
			http.MethodGet,
			http.MethodPost,
			http.MethodPut,
			http.MethodPatch,
			http.MethodDelete,
		},
		AllowedHeaders: []string{
			"Content-Type",
			"Authorization",
		},
		AllowCredentials: true,
	})
	handler :=c.Handler(gapi.HttpLogger(mux))

	httpServer :=http.Server{
		Handler: handler,
		Addr:config.HTTPServerAddress,
	}

	waitGroup.Go(func() error{
		log.Printf("start HTTP gateway server at %s", httpServer.Addr)
		err = httpServer.ListenAndServe()
		if err != nil {
			if errors.Is(err,http.ErrServerClosed){
				return nil
			}
			log.Fatal("Http server failed to serve",err)
			return err
		}
		return nil
	})

	waitGroup.Go(func() error{
		<-ctx.Done()
		zerologlog.Info().Msg("graceful shutdown http server")
		err:= httpServer.Shutdown(context.Background())
		if err !=nil{
			zerologlog.Error().Err(err).Msg("failed to shutdown http gateway server")
			return err
		}
		zerologlog.Info().Msg("http server is stopped")

		return nil
	})
	
}


func runGrpcServer(ctx context.Context,waitGroup *errgroup.Group,config util.Config , store db.Store,taskDistributor worker.TaskDistributor){
	server,err := gapi.NewServer(config,store,taskDistributor)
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

	waitGroup.Go(func() error{
		log.Printf("start gRPC server at %s",listener.Addr().String())
		err = grpcServer.Serve(listener)
		if err!=nil{
			if errors.Is(err,grpc.ErrServerStopped){
				return nil
			}
			zerologlog.Error().Err(err).Msg("grpc server failed to serve")
			return err
		}
		return nil
	})
	waitGroup.Go(func() error {
		<-ctx.Done()
		zerologlog.Info().Msg("graceful shutdown grpc server")

		grpcServer.GracefulStop()
		zerologlog.Info().Msg("grpc server is stopped")

		return nil
	})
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