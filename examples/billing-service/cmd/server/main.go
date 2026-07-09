package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/khosrotabar/go-rbac-api/examples/billing-service/config"
	"github.com/khosrotabar/go-rbac-api/examples/billing-service/internal/handler"
	"github.com/khosrotabar/go-rbac-api/examples/billing-service/internal/middleware"
	"github.com/khosrotabar/go-rbac-api/examples/billing-service/internal/service"
	"github.com/khosrotabar/go-rbac-api/pkg/rbacclient"
)

const shutdownTimeout = 10 * time.Second

func main() {
	cfg := config.Load()

	rbacClient, err := rbacclient.New(cfg.RBAC)
	if err != nil {
		log.Fatalf("create rbac client: %v", err)
	}
	defer rbacClient.Close()

	mux := http.NewServeMux()
	invoiceService := service.NewInvoiceService()
	invoiceHandler := handler.NewInvoiceHandler(invoiceService, rbacClient)
	invoiceHandler.Register(mux)

	server := &http.Server{
		Addr:              fmt.Sprintf(":%d", cfg.Port),
		Handler:           middleware.FakeAuth(rbacClient, mux),
		ReadHeaderTimeout: 5 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		log.Printf("billing service listening on %s", server.Addr)
		errCh <- server.ListenAndServe()
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)

	select {
	case sig := <-quit:
		log.Printf("received shutdown signal: %s", sig.String())
		ctx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
		defer cancel()
		if err := server.Shutdown(ctx); err != nil {
			log.Fatalf("billing server shutdown error: %v", err)
		}
	case err := <-errCh:
		if err != nil && err != http.ErrServerClosed {
			log.Fatalf("billing server error: %v", err)
		}
	}
}
