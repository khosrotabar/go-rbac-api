package config

import "time"

func Default() Config {
	return Config{
		Application: ApplicationConfig{
			Name:        "go-rbac-api",
			Environment: "local",
			Version:     "0.1.0",
			AutoMigrate: false,
		},
		HTTP: HTTPServerConfig{
			Host:         "0.0.0.0",
			Port:         8080,
			ReadTimeout:  10 * time.Second,
			WriteTimeout: 10 * time.Second,
		},
		GrpcServer: GrpcServerConfig{
			Host:              "0.0.0.0",
			Port:              9090,
			ReflectionEnabled: true,
		},
		GRPC: GrpcServerConfig{
			Host:              "0.0.0.0",
			Port:              9090,
			ReflectionEnabled: true,
		},
		Postgres: PostgresDbConfig{
			Driver:           "postgres",
			Host:             "localhost",
			Port:             5432,
			User:             "rbac_user",
			Password:         "rbac_password",
			DBName:           "rbac_db",
			Database:         "rbac_db",
			SSLMode:          "disable",
			TimeZone:         "UTC",
			MaxIdleConns:     10,
			MaxOpenConns:     50,
			ConnMaxLifetime:  time.Hour,
			MetricsEnabled:   true,
			PathOfMigrations: "migrations",
		},
		Log: LogConfig{
			Level:       "info",
			FileEnabled: true,
			FilePath:    "./logs/go-rbac-api.log",
			MaxLines:    10000,
			MaxSizeMB:   100,
			MaxBackups:  7,
			MaxAgeDays:  30,
			Compress:    true,
		},
		Trace: TraceConfig{
			Enabled:  true,
			Provider: "noop",
			EnableB3: true,
		},
		Metrics: MetricsConfig{
			Enabled: true,
			Path:    "/metrics",
		},
		Authorization: AuthorizationConfig{
			DecisionCacheEnabled: false,
			DecisionCacheTTL:     5 * time.Minute,
			AuditEnabled:         true,
		},
		Auth: AuthConfig{
			JWTSecret:       "local-dev-secret-change-me",
			Issuer:          "go-rbac-api",
			AccessTokenTTL:  15 * time.Minute,
			RefreshTokenTTL: 7 * 24 * time.Hour,
		},
	}
}
