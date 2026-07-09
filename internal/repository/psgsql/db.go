package psgsql

import (
	"fmt"

	"github.com/khosrotabar/go-rbac-api/config"
	"github.com/khosrotabar/go-rbac-api/pkg/metrics"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func NewDB(cfg config.PostgresDbConfig) (*gorm.DB, error) {
	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%d sslmode=%s TimeZone=%s",
		cfg.Host,
		cfg.User,
		cfg.Password,
		databaseName(cfg),
		cfg.Port,
		cfg.SSLMode,
		cfg.TimeZone,
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}

	sqlDB.SetMaxIdleConns(cfg.MaxIdleConns)
	sqlDB.SetMaxOpenConns(cfg.MaxOpenConns)
	sqlDB.SetConnMaxLifetime(cfg.ConnMaxLifetime)

	if cfg.MetricsEnabled {
		metrics.RegisterGORMCallbacks(db)
	}

	return db, nil
}

func databaseName(cfg config.PostgresDbConfig) string {
	if cfg.DBName != "" {
		return cfg.DBName
	}

	return cfg.Database
}
