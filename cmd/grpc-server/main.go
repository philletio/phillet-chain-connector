package main

import (
	"context"
	"fmt"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/sirupsen/logrus"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"

	"github.com/philletio/phillet-chain-connector/api/proto"
	"github.com/philletio/phillet-chain-connector/internal/config"
	"github.com/philletio/phillet-chain-connector/internal/repository"
	"github.com/philletio/phillet-chain-connector/internal/service"
)

func main() {
	// Настраиваем логирование
	logger := logrus.New()
	logger.SetFormatter(&logrus.JSONFormatter{})
	logger.SetLevel(logrus.InfoLevel)

	logger.Info("🚀 Starting Chain Connector Service")

	// Загружаем конфигурацию
	cfg, err := config.Load()
	if err != nil {
		logger.Fatalf("Failed to load config: %v", err)
	}

	logger.WithFields(logrus.Fields{
		"config": cfg.String(),
	}).Info("Configuration loaded")

	// Создаем репозиторий
	repo, err := repository.NewPostgresRepository(cfg.GetDSN(), logger)
	if err != nil {
		logger.Fatalf("Failed to create repository: %v", err)
	}
	defer repo.Close()

	// Проверяем подключение к базе данных
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := repo.Ping(ctx); err != nil {
		logger.Fatalf("Failed to ping database: %v", err)
	}

	logger.Info("✅ Database connection established")

	// Создаем gRPC сервер
	grpcServer := grpc.NewServer(
		grpc.UnaryInterceptor(loggingInterceptor(logger)),
	)

	// Создаем сервис
	chainService := service.NewChainConnectorService(repo, cfg, logger)

	// Регистрируем сервис
	proto.RegisterChainConnectorServiceServer(grpcServer, chainService)

	// Включаем reflection для grpcurl
	reflection.Register(grpcServer)

	// Создаем listener
	lis, err := net.Listen("tcp", fmt.Sprintf(":%d", cfg.Server.GRPCPort))
	if err != nil {
		logger.Fatalf("Failed to listen: %v", err)
	}

	logger.WithFields(logrus.Fields{
		"port": cfg.Server.GRPCPort,
	}).Info("gRPC server listening")

	// Запускаем сервер в горутине
	go func() {
		if err := grpcServer.Serve(lis); err != nil {
			logger.Fatalf("Failed to serve: %v", err)
		}
	}()

	// Ждем сигнала для graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("🛑 Shutting down Chain Connector Service")

	// Graceful shutdown
	_, cancel = context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	grpcServer.GracefulStop()

	logger.Info("✅ Chain Connector Service stopped gracefully")
}

// loggingInterceptor добавляет логирование для всех gRPC вызовов
func loggingInterceptor(logger *logrus.Logger) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
		start := time.Now()

		// Логируем входящий запрос
		logger.WithFields(logrus.Fields{
			"method": info.FullMethod,
			"start":  start,
		}).Debug("gRPC request started")

		// Выполняем обработчик
		resp, err := handler(ctx, req)

		// Логируем результат
		duration := time.Since(start)
		fields := logrus.Fields{
			"method":   info.FullMethod,
			"duration": duration,
		}

		if err != nil {
			fields["error"] = err.Error()
			logger.WithFields(fields).Error("gRPC request failed")
		} else {
			logger.WithFields(fields).Debug("gRPC request completed")
		}

		return resp, err
	}
}
