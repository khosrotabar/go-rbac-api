package httpserver

import (
	"github.com/khosrotabar/go-rbac-api/internal/server/httpserver/middleware"
	"github.com/khosrotabar/go-rbac-api/internal/server/httpserver/swaggerhandler"
	"github.com/khosrotabar/go-rbac-api/pkg/metrics"
	"github.com/labstack/echo/v4"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func (s Server) setup() {
	s.Router.HideBanner = true
	s.Router.HidePort = true
	s.Router.HTTPErrorHandler = ErrorHandler

	s.Router.Use(middleware.RequestID())
	s.Router.Use(middleware.Trace(s.config.Application.Name))
	s.Router.Use(middleware.RequestLogger())
	s.Router.Use(middleware.Metrics())
	s.Router.Use(middleware.Recover())

	s.Router.GET("/health", s.healthCheck)
	if metrics.Enabled() {
		s.Router.GET(s.config.Metrics.Path, echo.WrapHandler(promhttp.Handler()))
	}
	if swaggerhandler.EnabledFromEnv() {
		swaggerhandler.New().SetRoutes(s.Router)
	}

	api := s.Router.Group("/api/v1")
	require := func(resource string, action string) echo.MiddlewareFunc {
		return middleware.RequirePermission(s.authorizationService, "rbac", resource, action)
	}

	s.authHandler.SetRoutes(api, s.adminAuth, s.serviceAuth)
	s.userHandler.SetRoutes(
		api,
		s.adminAuth,
		require("users", "read"),
		require("users", "create"),
		require("users", "update"),
		require("users", "delete"),
	)
	s.roleHandler.SetRoutes(
		api,
		s.adminAuth,
		require("roles", "read"),
		require("roles", "create"),
		require("roles", "update"),
		require("roles", "delete"),
	)
	s.permissionHandler.SetRoutes(
		api,
		s.adminAuth,
		require("permissions", "read"),
		require("permissions", "create"),
		require("permissions", "update"),
		require("permissions", "delete"),
	)
	s.userRoleHandler.SetRoutes(
		api,
		s.adminAuth,
		require("user_roles", "read"),
		require("user_roles", "assign"),
		require("user_roles", "remove"),
	)
	s.rolePermissionHandler.SetRoutes(
		api,
		s.adminAuth,
		require("role_permissions", "read"),
		require("role_permissions", "assign"),
		require("role_permissions", "remove"),
	)
	s.authorizationHandler.SetRoutes(api, s.serviceAuth)
	s.identityHandler.SetRoutes(api, s.serviceAuth)
	s.serviceClientHandler.SetRoutes(
		api,
		s.adminAuth,
		require("service_clients", "read"),
		require("service_clients", "create"),
		require("service_clients", "delete"),
	)
	s.auditHandler.SetRoutes(api, s.adminAuth, require("audit_logs", "read"))
}
