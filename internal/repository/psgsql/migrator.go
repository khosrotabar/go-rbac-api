package psgsql

import (
	"log"

	"github.com/khosrotabar/go-rbac-api/config"
	"github.com/khosrotabar/go-rbac-api/pkg/logger"
	migrate "github.com/rubenv/sql-migrate"
	"go.uber.org/zap"
)

type Migrator struct {
	dialect    string
	dbConfig   config.PostgresDbConfig
	migrations *migrate.FileMigrationSource
}

func NewMigrator(dbConfig config.PostgresDbConfig) Migrator {
	migrationsDir := dbConfig.PathOfMigrations
	if migrationsDir == "" {
		migrationsDir = "migrations"
	}

	dialect := dbConfig.Driver
	if dialect == "" {
		dialect = "postgres"
	}

	return Migrator{
		dbConfig: dbConfig,
		dialect:  dialect,
		migrations: &migrate.FileMigrationSource{
			Dir: migrationsDir,
		},
	}
}

func (m Migrator) Up() error {
	applied, err := m.exec(migrate.Up)
	if err != nil {
		return err
	}

	logMigrationResult("database migrations applied", applied)
	return nil
}

func (m Migrator) Down() error {
	rolledBack, err := m.exec(migrate.Down)
	if err != nil {
		return err
	}

	logMigrationResult("database migrations rolled back", rolledBack)
	return nil
}

func (m Migrator) exec(direction migrate.MigrationDirection) (int, error) {
	db, err := NewDB(m.dbConfig)
	if err != nil {
		return 0, err
	}

	sqlDB, err := db.DB()
	if err != nil {
		return 0, err
	}
	defer func() {
		if err := sqlDB.Close(); err != nil {
			logMigrationError("close migration database connection failed", err)
		}
	}()

	migrate.SetTable("migrations")
	return migrate.Exec(sqlDB, m.dialect, m.migrations, direction)
}

func logMigrationResult(message string, count int) {
	if log := logger.L(); log != nil {
		log.Named("go-rbac-api").Info(message, zap.Int("count", count))
		return
	}

	log.Printf("%s: count=%d", message, count)
}

func logMigrationError(message string, err error) {
	if log := logger.L(); log != nil {
		log.Named("go-rbac-api").Warn(message, zap.Error(err))
		return
	}

	log.Printf("%s: %v", message, err)
}
