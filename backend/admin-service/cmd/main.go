package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/voice-diary/backend/admin-service/config"
	grpcdelivery "github.com/voice-diary/backend/admin-service/delivery/grpc"
	admindb "github.com/voice-diary/backend/admin-service/pkg/database"
	adminlogger "github.com/voice-diary/backend/admin-service/pkg/logger"
	adminmq "github.com/voice-diary/backend/admin-service/pkg/rabbitmq"
	"github.com/voice-diary/backend/admin-service/repository/postgres"
	"github.com/voice-diary/backend/admin-service/service"
	adminpb "github.com/voice-diary/backend/internal/gen/admin"
	authpb "github.com/voice-diary/backend/internal/gen/auth"
	diarypb "github.com/voice-diary/backend/internal/gen/diary"
	searchpb "github.com/voice-diary/backend/internal/gen/search"
	storagepb "github.com/voice-diary/backend/internal/gen/storage"
	"github.com/voice-diary/backend/internal/pkg/grpcutil"
	"go.uber.org/zap"
)

func main() {
	cfg := config.Load()
	log, err := adminlogger.New(cfg.LogLevel)
	if err != nil {
		panic(err)
	}
	defer log.Sync()

	db, err := admindb.Connect(cfg.DSN())
	if err != nil {
		log.Fatal("failed to connect postgres", zap.Error(err))
	}
	defer db.Close()

	mq, err := adminmq.New(cfg.RabbitMQURL)
	if err != nil {
		log.Warn("failed to connect rabbitmq", zap.Error(err))
	}
	if mq != nil {
		defer mq.Close()
	}

	authConn, err := grpcutil.NewClient(cfg.AuthServiceAddr)
	if err != nil {
		log.Fatal("failed to connect auth service", zap.Error(err))
	}
	defer grpcutil.CloseConnection(authConn)
	diaryConn, err := grpcutil.NewClient(cfg.DiaryServiceAddr)
	if err != nil {
		log.Fatal("failed to connect diary service", zap.Error(err))
	}
	defer grpcutil.CloseConnection(diaryConn)
	storageConn, err := grpcutil.NewClient(cfg.StorageServiceAddr)
	if err != nil {
		log.Fatal("failed to connect storage service", zap.Error(err))
	}
	defer grpcutil.CloseConnection(storageConn)
	searchConn, err := grpcutil.NewClient(cfg.SearchServiceAddr)
	if err != nil {
		log.Fatal("failed to connect search service", zap.Error(err))
	}
	defer grpcutil.CloseConnection(searchConn)

	authClient := authpb.NewAuthServiceClient(authConn)
	diaryClient := diarypb.NewDiaryServiceClient(diaryConn)
	storageClient := storagepb.NewStorageServiceClient(storageConn)
	searchClient := searchpb.NewSearchServiceClient(searchConn)

	userRepo := postgres.NewUserRepository(db)
	entryRepo := postgres.NewEntryRepository(diaryClient)
	statsRepo := postgres.NewStatsRepository(userRepo, diaryClient)
	settingsRepo := postgres.NewSettingsRepository(db)
	adminLogRepo := postgres.NewAdminLogRepository(db)

	userService := service.NewUserService(userRepo, diaryClient, storageClient, searchClient)
	statsService := service.NewStatsService(statsRepo, userRepo, mq)
	settingsService := service.NewSettingsService(settingsRepo)
	adminLogService := service.NewAdminLogService(adminLogRepo)

	grpcServer := grpcutil.NewServer(cfg.GRPCPort)
	adminpb.RegisterAdminServiceServer(grpcServer.Server, grpcdelivery.NewServer(
		authClient,
		diaryClient,
		userService,
		settingsService,
		statsService,
		adminLogService,
		entryRepo,
		log,
	))

	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"healthy"}`))
	})
	httpServer := &http.Server{
		Addr:         ":" + cfg.HTTPPort,
		Handler:      mux,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 5 * time.Second,
	}

	go func() {
		log.Info("starting admin grpc server", zap.String("port", cfg.GRPCPort))
		if err := grpcServer.Start(); err != nil {
			log.Fatal("grpc failed", zap.Error(err))
		}
	}()
	go func() {
		log.Info("starting admin health server", zap.String("port", cfg.HTTPPort))
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal("health server failed", zap.Error(err))
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	grpcServer.GracefulStop()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = httpServer.Shutdown(ctx)
}
