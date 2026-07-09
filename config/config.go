package config

import "time"

type Config struct {
	Application   ApplicationConfig   `mapstructure:"application"`
	HTTP          HTTPServerConfig    `mapstructure:"http"`
	GrpcServer    GrpcServerConfig    `mapstructure:"grpc_server"`
	GRPC          GrpcServerConfig    `mapstructure:"grpc"`
	Postgres      PostgresDbConfig    `mapstructure:"postgres"`
	Log           LogConfig           `mapstructure:"log"`
	Trace         TraceConfig         `mapstructure:"trace"`
	Metrics       MetricsConfig       `mapstructure:"metrics"`
	Authorization AuthorizationConfig `mapstructure:"authorization"`
	Auth          AuthConfig          `mapstructure:"auth"`
}

type ApplicationConfig struct {
	Name        string `mapstructure:"name"`
	Environment string `mapstructure:"environment"`
	Version     string `mapstructure:"version"`
	AutoMigrate bool   `mapstructure:"auto_migrate"`
}

type HTTPServerConfig struct {
	Host         string        `mapstructure:"host"`
	Port         int           `mapstructure:"port"`
	ReadTimeout  time.Duration `mapstructure:"read_timeout"`
	WriteTimeout time.Duration `mapstructure:"write_timeout"`
}

type GrpcServerConfig struct {
	Host              string `mapstructure:"host"`
	Port              int    `mapstructure:"port"`
	ReflectionEnabled bool   `mapstructure:"reflection_enabled"`
}

type PostgresDbConfig struct {
	Driver           string        `mapstructure:"driver"`
	Host             string        `mapstructure:"host"`
	Port             int           `mapstructure:"port"`
	User             string        `mapstructure:"user"`
	Password         string        `mapstructure:"password"`
	DBName           string        `mapstructure:"dbname"`
	Database         string        `mapstructure:"database"`
	SSLMode          string        `mapstructure:"ssl_mode"`
	TimeZone         string        `mapstructure:"time_zone"`
	MaxIdleConns     int           `mapstructure:"max_idle_conns"`
	MaxOpenConns     int           `mapstructure:"max_open_conns"`
	ConnMaxLifetime  time.Duration `mapstructure:"conn_max_lifetime"`
	MetricsEnabled   bool          `mapstructure:"metrics_enabled"`
	PathOfMigrations string        `mapstructure:"path_of_migrations"`
}

type LogConfig struct {
	Level       string `mapstructure:"level"`
	FileEnabled bool   `mapstructure:"file_enabled"`
	FilePath    string `mapstructure:"file_path"`
	MaxLines    int    `mapstructure:"max_lines"`
	MaxSizeMB   int    `mapstructure:"max_size_mb"`
	MaxBackups  int    `mapstructure:"max_backups"`
	MaxAgeDays  int    `mapstructure:"max_age_days"`
	Compress    bool   `mapstructure:"compress"`
}

type TraceConfig struct {
	Enabled  bool   `mapstructure:"enabled"`
	Provider string `mapstructure:"provider"`
	EnableB3 bool   `mapstructure:"enable_b3"`
}

type MetricsConfig struct {
	Enabled bool   `mapstructure:"enabled"`
	Path    string `mapstructure:"path"`
}

type AuthorizationConfig struct {
	DecisionCacheEnabled bool          `mapstructure:"decision_cache_enabled"`
	DecisionCacheTTL     time.Duration `mapstructure:"decision_cache_ttl"`
	AuditEnabled         bool          `mapstructure:"audit_enabled"`
}

type AuthConfig struct {
	JWTSecret       string        `mapstructure:"jwt_secret"`
	Issuer          string        `mapstructure:"issuer"`
	AccessTokenTTL  time.Duration `mapstructure:"access_token_ttl"`
	RefreshTokenTTL time.Duration `mapstructure:"refresh_token_ttl"`
}
