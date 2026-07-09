package grpcserver

import (
	"github.com/khosrotabar/go-rbac-api/config"
	appserver "github.com/khosrotabar/go-rbac-api/internal/server"
)

func Setup(cfg config.Config, services appserver.Services) *Server {
	return New(cfg.GrpcServer, services)
}
