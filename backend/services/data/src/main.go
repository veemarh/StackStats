package main

import (
	"context"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/grpc-ecosystem/go-grpc-middleware/v2/interceptors/logging"
	"github.com/joho/godotenv"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"

	questionv1 "StackStats/gen/go/question/v1"
	"StackStats/pkg/logger"
	"StackStats/services/data/internal/cache"
	"StackStats/services/data/internal/config"
	"StackStats/services/data/internal/handler"
	"StackStats/services/data/internal/httpapi"
	"StackStats/services/data/internal/repository"
)

func main() {
	logg, file, err := logger.New("data.log")
	if err != nil {
		os.Exit(1)
	}
	defer file.Close()

	_ = godotenv.Load("services/data/.env")
	_ = godotenv.Load(".env")

	cfg, err := config.New()
	if err != nil {
		logg.Error("config load failed", "err", err)
		os.Exit(1)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	client, err := mongo.Connect(ctx, options.Client().ApplyURI(cfg.DBURI))
	if err != nil {
		logg.Error("mongo connect", "err", err)
		os.Exit(1)
	}
	defer client.Disconnect(context.Background())

	if err := client.Ping(ctx, nil); err != nil {
		logg.Error("mongo ping", "err", err)
		os.Exit(1)
	}

	db := client.Database("stack")
	questions := db.Collection("questions")
	repo := repository.NewQuestionRepo(questions, logg)
	if err := repo.EnsureIndexes(context.Background()); err != nil {
		logg.Warn("ensure indexes", "err", err)
	}

	store := cache.New(30 * time.Minute)
	h := handler.NewQuestionHandler(repo, store)
	api := httpapi.New(repo, logg, store)
	api.WarmAnalyticsCache()
	logg.Info("analytics cache warm started")

	lis, err := net.Listen("tcp", cfg.GRPCAddr)
	if err != nil {
		logg.Error("grpc listen failed", "err", err)
		os.Exit(1)
	}

	loggingOpts := []logging.Option{
		logging.WithLogOnEvents(logging.PayloadReceived, logging.PayloadSent),
	}
	grpcSrv := grpc.NewServer(
		grpc.ChainUnaryInterceptor(
			logging.UnaryServerInterceptor(logger.InterceptorLogger(logg), loggingOpts...),
		),
	)
	questionv1.RegisterQuestionServiceServer(grpcSrv, h)
	reflection.Register(grpcSrv)

	httpSrv := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           api.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		logg.Info("[data] gRPC listening", "addr", cfg.GRPCAddr)
		if serveErr := grpcSrv.Serve(lis); serveErr != nil {
			logg.Error("grpc serve failed", "err", serveErr)
		}
	}()

	go func() {
		logg.Info("[data] HTTP listening", "addr", cfg.HTTPAddr)
		if serveErr := httpSrv.ListenAndServe(); serveErr != nil && serveErr != http.ErrServerClosed {
			logg.Error("http serve failed", "err", serveErr)
			os.Exit(1)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop

	logg.Info("shutting down")
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer shutdownCancel()
	_ = httpSrv.Shutdown(shutdownCtx)
	grpcSrv.GracefulStop()
}
