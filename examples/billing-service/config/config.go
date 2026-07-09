package config

import (
	"os"
	"strconv"
	"strings"

	"github.com/khosrotabar/go-rbac-api/pkg/rbacclient"
)

type Config struct {
	Port int
	RBAC rbacclient.Config
}

func Load() Config {
	transport := rbacclient.Transport(envString("RBAC_TRANSPORT", string(rbacclient.TransportGRPC)))

	return Config{
		Port: envInt("BILLING_PORT", 8081),
		RBAC: rbacclient.Config{
			Transport:     transport,
			BaseURL:       envString("RBAC_HTTP_BASE_URL", "http://localhost:8080"),
			GRPCAddress:   envString("RBAC_GRPC_ADDRESS", "localhost:9090"),
			GRPCPlaintext: envBool("RBAC_GRPC_PLAINTEXT", true),
			ServiceName:   envString("RBAC_SERVICE_NAME", "billing-service"),
			ServiceKey:    envString("RBAC_SERVICE_KEY", "rbac_sk_demo_billing_service_key"),
		},
	}
}

func envString(key string, fallback string) string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}

	return value
}

func envInt(key string, fallback int) int {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}

	return parsed
}

func envBool(key string, fallback bool) bool {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return fallback
	}

	return parsed
}
