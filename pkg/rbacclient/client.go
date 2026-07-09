package rbacclient

import (
	"strings"
	"time"
)

const defaultTimeout = 5 * time.Second

func New(cfg Config) (Client, error) {
	if cfg.Timeout == 0 {
		cfg.Timeout = defaultTimeout
	}
	if cfg.Transport == "" {
		cfg.Transport = TransportHTTP
	}
	if strings.TrimSpace(cfg.ServiceName) == "" {
		return nil, configError("service name is required")
	}
	if strings.TrimSpace(cfg.ServiceKey) == "" {
		return nil, configError("service key is required")
	}

	switch cfg.Transport {
	case TransportHTTP:
		if strings.TrimSpace(cfg.BaseURL) == "" {
			return nil, configError("base URL is required for HTTP transport")
		}
		return newHTTPClient(cfg), nil
	case TransportGRPC:
		if strings.TrimSpace(cfg.GRPCAddress) == "" {
			return nil, configError("gRPC address is required for gRPC transport")
		}
		return newGRPCClient(cfg)
	default:
		return nil, configError("unknown transport")
	}
}
