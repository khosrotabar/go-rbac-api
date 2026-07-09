package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/khosrotabar/go-rbac-api/config"
	"github.com/khosrotabar/go-rbac-api/internal/repository/psgsql"
	appserver "github.com/khosrotabar/go-rbac-api/internal/server"
	"github.com/khosrotabar/go-rbac-api/internal/server/grpcserver"
	"github.com/khosrotabar/go-rbac-api/pkg/logger"
	"github.com/khosrotabar/go-rbac-api/pkg/metrics"
	"github.com/khosrotabar/go-rbac-api/pkg/tracer"
	"go.uber.org/zap"
)

const shutdownTimeout = 10 * time.Second

func printBanner() {
	banner := `
****************************************************************
*                                                              *
*                    GO RBAC gRPC API                          *
*                                                              *
*              Service-to-Service Authorization                *
*                                                              *
****************************************************************

`
	fmt.Println(banner)
}

func main() {
	printBanner()

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("failed to load configuration: %v", err)
	}

	appLogger, err := logger.Init(logger.Config{
		Level:       cfg.Log.Level,
		FileEnabled: cfg.Log.FileEnabled,
		FilePath:    cfg.Log.FilePath,
		MaxLines:    cfg.Log.MaxLines,
		MaxSizeMB:   cfg.Log.MaxSizeMB,
		MaxBackups:  cfg.Log.MaxBackups,
		MaxAgeDays:  cfg.Log.MaxAgeDays,
		Compress:    cfg.Log.Compress,
	}, cfg.Application.Name, cfg.Application.Environment)
	if err != nil {
		log.Fatalf("failed to initialize logger: %v", err)
	}
	defer logger.Sync()

	ctx := context.Background()
	tracerProvider, err := tracer.Init(ctx, tracer.Config{
		Enabled:     cfg.Trace.Enabled,
		ServiceName: cfg.Application.Name,
		Environment: cfg.Application.Environment,
		EnableB3:    cfg.Trace.EnableB3,
	})
	if err != nil {
		appLogger.Fatal("failed to initialize tracer", zap.Error(err))
	}
	defer func() {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := tracerProvider.Shutdown(shutdownCtx); err != nil {
			appLogger.Error("failed to shut down tracer provider", zap.Error(err))
		}
	}()

	metrics.Init(metrics.Config{Enabled: cfg.Metrics.Enabled})

	if cfg.Application.AutoMigrate {
		migrator := psgsql.NewMigrator(cfg.Postgres)
		if err := migrator.Up(); err != nil {
			appLogger.Fatal("migration failed", zap.Error(err))
		}
	}

	dependencies, err := appserver.SetupService(cfg)
	if err != nil {
		appLogger.Fatal("failed to setup services", zap.Error(err))
	}

	server := grpcserver.Setup(cfg, dependencies.Services)
	serverErr := make(chan error, 1)
	go func() {
		serverErr <- server.Serve()
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)

	select {
	case sig := <-quit:
		appLogger.Info("received shutdown signal, shutting down gRPC server", zap.String("signal", sig.String()))
		stopped := make(chan struct{})
		go func() {
			server.GracefulStop()
			close(stopped)
		}()

		select {
		case <-stopped:
		case <-time.After(shutdownTimeout):
			appLogger.Warn("gRPC graceful shutdown timed out; forcing stop")
			server.Stop()
		}
	case err := <-serverErr:
		if err != nil {
			appLogger.Fatal("gRPC server stopped with error", zap.Error(err))
		}
	}
}
