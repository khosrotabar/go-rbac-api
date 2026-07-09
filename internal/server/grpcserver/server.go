package grpcserver

import (
	"fmt"
	"net"

	rbacv1 "github.com/khosrotabar/go-rbac-api/api/gen/go/rbac/v1"
	"github.com/khosrotabar/go-rbac-api/config"
	appserver "github.com/khosrotabar/go-rbac-api/internal/server"
	"github.com/khosrotabar/go-rbac-api/internal/server/grpcserver/interceptor"
	"github.com/khosrotabar/go-rbac-api/internal/server/grpcserver/rbachandler"
	"github.com/khosrotabar/go-rbac-api/pkg/logger"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

type Server struct {
	cfg        config.GrpcServerConfig
	grpcServer *grpc.Server
}

func New(cfg config.GrpcServerConfig, services appserver.Services) *Server {
	grpcServer := grpc.NewServer(
		grpc.ChainUnaryInterceptor(
			interceptor.RequestContext(),
			interceptor.ServiceAuth(services.ServiceClient),
			ErrorMapper(),
		),
	)

	handler := rbachandler.New(services.Authorization, services.Identity, services.Auth)
	rbacv1.RegisterRBACServiceServer(grpcServer, handler)

	if cfg.ReflectionEnabled {
		reflection.Register(grpcServer)
	}

	return &Server{
		cfg:        cfg,
		grpcServer: grpcServer,
	}
}

func (s *Server) Address() string {
	host := s.cfg.Host
	if host == "" {
		host = "0.0.0.0"
	}

	port := s.cfg.Port
	if port == 0 {
		port = 9090
	}

	return fmt.Sprintf("%s:%d", host, port)
}

func (s *Server) Serve() error {
	listener, err := net.Listen("tcp", s.Address())
	if err != nil {
		return fmt.Errorf("listen grpc: %w", err)
	}

	logger.L().Info("starting gRPC server", zap.String("address", s.Address()))
	if err := s.grpcServer.Serve(listener); err != nil {
		return fmt.Errorf("serve grpc: %w", err)
	}

	return nil
}

func (s *Server) GracefulStop() {
	s.grpcServer.GracefulStop()
}

func (s *Server) Stop() {
	s.grpcServer.Stop()
}
