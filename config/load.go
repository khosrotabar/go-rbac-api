package config

import (
	"strings"
	"time"

	"github.com/spf13/viper"
)

func Load() (Config, error) {
	cfg := Default()

	v := viper.New()
	v.SetConfigName("config")
	v.SetConfigType("yml")
	v.AddConfigPath("./config")
	v.AddConfigPath(".")

	v.SetEnvPrefix("RBAC")
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()
	if err := v.BindEnv("auth.jwt_secret", "JWT_SECRET"); err != nil {
		return Config{}, err
	}
	v.RegisterAlias("postgres.time_zone", "postgres.timezone")
	v.RegisterAlias("postgres.dbname", "postgres.database")
	v.RegisterAlias("grpc.host", "grpc_server.host")
	v.RegisterAlias("grpc.port", "grpc_server.port")
	v.RegisterAlias("grpc.reflection_enabled", "grpc_server.reflection_enabled")

	setDefaults(v, cfg)

	if err := v.ReadInConfig(); err != nil {
		return Config{}, err
	}

	if err := v.Unmarshal(&cfg); err != nil {
		return Config{}, err
	}

	normalize(&cfg)

	return cfg, nil
}

func normalize(cfg *Config) {
	if cfg.Postgres.DBName == "" {
		cfg.Postgres.DBName = cfg.Postgres.Database
	}
	if cfg.Postgres.Database == "" {
		cfg.Postgres.Database = cfg.Postgres.DBName
	}
	if cfg.Postgres.Driver == "" {
		cfg.Postgres.Driver = "postgres"
	}
	if cfg.GrpcServer.Host == "" {
		cfg.GrpcServer.Host = cfg.GRPC.Host
	}
	if cfg.GrpcServer.Port == 0 {
		cfg.GrpcServer.Port = cfg.GRPC.Port
	}
	if cfg.GRPC.Host == "" {
		cfg.GRPC.Host = cfg.GrpcServer.Host
	}
	if cfg.GRPC.Port == 0 {
		cfg.GRPC.Port = cfg.GrpcServer.Port
	}
	if cfg.Postgres.PathOfMigrations == "" {
		cfg.Postgres.PathOfMigrations = "migrations"
	}
	if cfg.Postgres.TimeZone == "" {
		cfg.Postgres.TimeZone = "UTC"
	}
	if cfg.Auth.JWTSecret == "" {
		cfg.Auth.JWTSecret = "local-dev-secret-change-me"
	}
	if cfg.Auth.Issuer == "" {
		cfg.Auth.Issuer = "go-rbac-api"
	}
	if cfg.Auth.AccessTokenTTL == 0 {
		cfg.Auth.AccessTokenTTL = 15 * time.Minute
	}
	if cfg.Auth.RefreshTokenTTL == 0 {
		cfg.Auth.RefreshTokenTTL = 7 * 24 * time.Hour
	}
}

func setDefaults(v *viper.Viper, cfg Config) {
	v.SetDefault("application.name", cfg.Application.Name)
	v.SetDefault("application.environment", cfg.Application.Environment)
	v.SetDefault("application.version", cfg.Application.Version)
	v.SetDefault("application.auto_migrate", cfg.Application.AutoMigrate)

	v.SetDefault("http.host", cfg.HTTP.Host)
	v.SetDefault("http.port", cfg.HTTP.Port)
	v.SetDefault("http.read_timeout", cfg.HTTP.ReadTimeout)
	v.SetDefault("http.write_timeout", cfg.HTTP.WriteTimeout)

	v.SetDefault("grpc_server.host", cfg.GrpcServer.Host)
	v.SetDefault("grpc_server.port", cfg.GrpcServer.Port)
	v.SetDefault("grpc_server.reflection_enabled", cfg.GrpcServer.ReflectionEnabled)
	v.SetDefault("grpc.host", cfg.GRPC.Host)
	v.SetDefault("grpc.port", cfg.GRPC.Port)
	v.SetDefault("grpc.reflection_enabled", cfg.GRPC.ReflectionEnabled)

	v.SetDefault("postgres.driver", cfg.Postgres.Driver)
	v.SetDefault("postgres.host", cfg.Postgres.Host)
	v.SetDefault("postgres.port", cfg.Postgres.Port)
	v.SetDefault("postgres.user", cfg.Postgres.User)
	v.SetDefault("postgres.password", cfg.Postgres.Password)
	v.SetDefault("postgres.dbname", cfg.Postgres.DBName)
	v.SetDefault("postgres.database", cfg.Postgres.Database)
	v.SetDefault("postgres.ssl_mode", cfg.Postgres.SSLMode)
	v.SetDefault("postgres.time_zone", cfg.Postgres.TimeZone)
	v.SetDefault("postgres.max_idle_conns", cfg.Postgres.MaxIdleConns)
	v.SetDefault("postgres.max_open_conns", cfg.Postgres.MaxOpenConns)
	v.SetDefault("postgres.conn_max_lifetime", cfg.Postgres.ConnMaxLifetime)
	v.SetDefault("postgres.metrics_enabled", cfg.Postgres.MetricsEnabled)
	v.SetDefault("postgres.path_of_migrations", cfg.Postgres.PathOfMigrations)

	v.SetDefault("log.level", cfg.Log.Level)
	v.SetDefault("log.file_enabled", cfg.Log.FileEnabled)
	v.SetDefault("log.file_path", cfg.Log.FilePath)
	v.SetDefault("log.max_lines", cfg.Log.MaxLines)
	v.SetDefault("log.max_size_mb", cfg.Log.MaxSizeMB)
	v.SetDefault("log.max_backups", cfg.Log.MaxBackups)
	v.SetDefault("log.max_age_days", cfg.Log.MaxAgeDays)
	v.SetDefault("log.compress", cfg.Log.Compress)

	v.SetDefault("trace.enabled", cfg.Trace.Enabled)
	v.SetDefault("trace.provider", cfg.Trace.Provider)
	v.SetDefault("trace.enable_b3", cfg.Trace.EnableB3)

	v.SetDefault("metrics.enabled", cfg.Metrics.Enabled)
	v.SetDefault("metrics.path", cfg.Metrics.Path)

	v.SetDefault("authorization.decision_cache_enabled", cfg.Authorization.DecisionCacheEnabled)
	v.SetDefault("authorization.decision_cache_ttl", cfg.Authorization.DecisionCacheTTL)
	v.SetDefault("authorization.audit_enabled", cfg.Authorization.AuditEnabled)

	v.SetDefault("auth.jwt_secret", cfg.Auth.JWTSecret)
	v.SetDefault("auth.issuer", cfg.Auth.Issuer)
	v.SetDefault("auth.access_token_ttl", cfg.Auth.AccessTokenTTL)
	v.SetDefault("auth.refresh_token_ttl", cfg.Auth.RefreshTokenTTL)
}
