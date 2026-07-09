package main

import (
	"context"
	"fmt"
	"log"

	"github.com/khosrotabar/go-rbac-api/config"
	"github.com/khosrotabar/go-rbac-api/internal/repository/psgsql"
	"github.com/khosrotabar/go-rbac-api/internal/seed"
	"github.com/khosrotabar/go-rbac-api/pkg/logger"
	"go.uber.org/zap"
)

func main() {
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
	if cfg.Application.AutoMigrate {
		migrator := psgsql.NewMigrator(cfg.Postgres)
		if err := migrator.Up(); err != nil {
			appLogger.Fatal("migration failed", zap.Error(err))
		}
	}

	db, err := psgsql.NewDB(cfg.Postgres)
	if err != nil {
		appLogger.Fatal("failed to open database", zap.Error(err))
	}

	sqlDB, err := db.DB()
	if err != nil {
		appLogger.Fatal("failed to get database handle", zap.Error(err))
	}
	defer func() {
		if err := sqlDB.Close(); err != nil {
			appLogger.Warn("failed to close database connection", zap.Error(err))
		}
	}()

	result, err := seed.New(db).SeedRBACDemo(ctx)
	if err != nil {
		appLogger.Fatal("seed failed", zap.Error(err))
	}

	printResult(result)
}

func printResult(result *seed.Result) {
	fmt.Println("Seed completed successfully.")
	fmt.Println()
	fmt.Printf("Users: created=%d reused=%d\n", result.Users.Created, result.Users.Reused)
	fmt.Printf("Roles: created=%d reused=%d\n", result.Roles.Created, result.Roles.Reused)
	fmt.Printf("Permissions: created=%d reused=%d\n", result.Permissions.Created, result.Permissions.Reused)
	fmt.Printf("Service clients: created=%d reused=%d\n", result.ServiceClients.Created, result.ServiceClients.Reused)
	fmt.Printf("User role assignments: created=%d reused=%d\n", result.UserRoleAssignments.Created, result.UserRoleAssignments.Reused)
	fmt.Printf("Role permission assignments: created=%d reused=%d\n", result.RolePermissionAssignments.Created, result.RolePermissionAssignments.Reused)
	fmt.Println()
	fmt.Println("Demo users:")
	fmt.Printf("admin@example.com   %s\n", result.DemoUsers["admin@example.com"])
	fmt.Printf("finance@example.com %s\n", result.DemoUsers["finance@example.com"])
	fmt.Printf("viewer@example.com  %s\n", result.DemoUsers["viewer@example.com"])
	fmt.Println()
	fmt.Println("Demo local logins:")
	fmt.Println("email: admin@example.com")
	fmt.Println("password: Admin@123456!")
	fmt.Println("email: finance@example.com")
	fmt.Println("password: Finance@123456!")
	fmt.Println("email: viewer@example.com")
	fmt.Println("password: Viewer@123456!")
	fmt.Println()
	fmt.Println("Demo external subjects:")
	fmt.Println("admin@example.com   local/demo-admin-sub")
	fmt.Println("finance@example.com local/demo-finance-sub")
	fmt.Println("viewer@example.com  local/demo-viewer-sub")
	fmt.Println()
	fmt.Println("Demo service client:")
	fmt.Println("X-Service-Name: billing-service")
	fmt.Println("X-Service-Key: rbac_sk_demo_billing_service_key")
	fmt.Println()
	fmt.Println("Try:")
	fmt.Printf("curl -X POST http://localhost:8080/api/v1/authorize \\\n")
	fmt.Printf("  -H \"Content-Type: application/json\" \\\n")
	fmt.Printf("  -H \"X-Service-Name: billing-service\" \\\n")
	fmt.Printf("  -H \"X-Service-Key: rbac_sk_demo_billing_service_key\" \\\n")
	fmt.Printf("  -d '{\"identity_provider\":\"local\",\"subject\":\"demo-finance-sub\",\"service\":\"billing\",\"resource\":\"invoices\",\"action\":\"approve\"}'\n")
	fmt.Println()
	fmt.Printf("curl -X POST http://localhost:8080/api/v1/authorize \\\n")
	fmt.Printf("  -H \"Content-Type: application/json\" \\\n")
	fmt.Printf("  -H \"X-Service-Name: billing-service\" \\\n")
	fmt.Printf("  -H \"X-Service-Key: rbac_sk_demo_billing_service_key\" \\\n")
	fmt.Printf("  -d '{\"identity_provider\":\"local\",\"subject\":\"demo-finance-sub\",\"service\":\"billing\",\"resource\":\"invoices\",\"action\":\"delete\"}'\n")
}
