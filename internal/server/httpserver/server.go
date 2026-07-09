package httpserver

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/khosrotabar/go-rbac-api/config"
	appserver "github.com/khosrotabar/go-rbac-api/internal/server"
	"github.com/khosrotabar/go-rbac-api/internal/server/httpserver/audithandler"
	"github.com/khosrotabar/go-rbac-api/internal/server/httpserver/authhandler"
	"github.com/khosrotabar/go-rbac-api/internal/server/httpserver/authorizationhandler"
	"github.com/khosrotabar/go-rbac-api/internal/server/httpserver/identityhandler"
	"github.com/khosrotabar/go-rbac-api/internal/server/httpserver/middleware"
	"github.com/khosrotabar/go-rbac-api/internal/server/httpserver/permissionhandler"
	"github.com/khosrotabar/go-rbac-api/internal/server/httpserver/rolehandler"
	"github.com/khosrotabar/go-rbac-api/internal/server/httpserver/rolepermissionhandler"
	"github.com/khosrotabar/go-rbac-api/internal/server/httpserver/serviceclienthandler"
	"github.com/khosrotabar/go-rbac-api/internal/server/httpserver/userhandler"
	"github.com/khosrotabar/go-rbac-api/internal/server/httpserver/userrolehandler"
	"github.com/khosrotabar/go-rbac-api/internal/service/authorizationservice"
	"github.com/khosrotabar/go-rbac-api/pkg/logger"
	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
)

type Server struct {
	config                config.Config
	Router                *echo.Echo
	userHandler           userhandler.Handler
	authHandler           authhandler.Handler
	roleHandler           rolehandler.Handler
	permissionHandler     permissionhandler.Handler
	userRoleHandler       userrolehandler.Handler
	rolePermissionHandler rolepermissionhandler.Handler
	authorizationHandler  authorizationhandler.Handler
	identityHandler       identityhandler.Handler
	serviceClientHandler  serviceclienthandler.Handler
	auditHandler          audithandler.Handler
	serviceAuth           echo.MiddlewareFunc
	adminAuth             echo.MiddlewareFunc
	authorizationService  authorizationservice.Service
}

func New(cfg config.Config, services appserver.Services) Server {
	return Server{
		Router:                echo.New(),
		config:                cfg,
		userHandler:           userhandler.New(services.User),
		authHandler:           authhandler.New(services.Auth),
		roleHandler:           rolehandler.New(services.Role),
		permissionHandler:     permissionhandler.New(services.Permission),
		userRoleHandler:       userrolehandler.New(services.UserRole),
		rolePermissionHandler: rolepermissionhandler.New(services.RolePermission),
		authorizationHandler:  authorizationhandler.New(services.Authorization),
		identityHandler:       identityhandler.New(services.Identity),
		serviceClientHandler:  serviceclienthandler.New(services.ServiceClient),
		auditHandler:          audithandler.New(services.Audit),
		serviceAuth:           middleware.ServiceAuth(services.ServiceClient),
		adminAuth:             middleware.AdminAuth(services.Auth),
		authorizationService:  services.Authorization,
	}
}

func (s Server) Serve() {
	s.Router.Server.ReadTimeout = s.config.HTTP.ReadTimeout
	s.Router.Server.WriteTimeout = s.config.HTTP.WriteTimeout
	s.setup()

	address := s.address()
	logger.L().Named(s.config.Application.Name).Info("starting HTTP server", zap.String("address", address))
	if err := s.Router.Start(address); err != nil && !errors.Is(err, http.ErrServerClosed) {
		logger.L().Named(s.config.Application.Name).Fatal("router start error", zap.Error(err))
	}
}

func (s Server) address() string {
	host := s.config.HTTP.Host
	if host == "" {
		host = "0.0.0.0"
	}

	port := s.config.HTTP.Port
	if port == 0 {
		port = 8080
	}

	return fmt.Sprintf("%s:%d", host, port)
}
