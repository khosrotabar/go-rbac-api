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
	server2 "github.com/khosrotabar/go-rbac-api/internal/server"
	"github.com/khosrotabar/go-rbac-api/internal/server/httpserver"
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
*    ██████╗  ██████╗     ██████╗ ██████╗  █████╗  ██████╗     *
*   ██╔════╝ ██╔═══██╗    ██╔══██╗██╔══██╗██╔══██╗██╔════╝     *
*   ██║  ███╗██║   ██║    ██████╔╝██████╔╝███████║██║          *
*   ██║   ██║██║   ██║    ██╔══██╗██╔══██╗██╔══██║██║          *
*   ╚██████╔╝╚██████╔╝    ██║  ██║██████╔╝██║  ██║╚██████╗     *
*    ╚═════╝  ╚═════╝     ╚═╝  ╚═╝╚═════╝ ╚═╝  ╚═╝ ╚═════╝     *
*                                                              *
*                 Reusable Authorization Service               *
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
	if cfg.Auth.JWTSecret == "local-dev-secret-change-me" {
		appLogger.Warn("using default local JWT secret; set JWT_SECRET in production")
	}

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

	dependencies, err := server2.SetupService(cfg)
	if err != nil {
		appLogger.Fatal("failed to setup services", zap.Error(err))
	}

	server := httpserver.New(cfg, dependencies.Services)

	go func() {
		server.Serve()
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	sig := <-quit

	ctxWithTimeout, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()

	if err := server.Router.Shutdown(ctxWithTimeout); err != nil {
		logger.LoggerWithContext(ctxWithTimeout).Named(cfg.Application.Name).Fatal("http server shutdown error", zap.Error(err))
	}

	logger.LoggerWithContext(ctxWithTimeout).Named(cfg.Application.Name).Info(
		"received shutdown signal, shutting down gracefully",
		zap.String("signal", sig.String()),
	)
}
