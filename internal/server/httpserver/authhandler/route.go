package authhandler

import "github.com/labstack/echo/v4"

func (h Handler) SetRoutes(e *echo.Group, adminAuth echo.MiddlewareFunc, serviceAuth echo.MiddlewareFunc) {
	auth := e.Group("/auth")
	auth.POST("/login", h.Login)
	auth.POST("/refresh", h.RefreshSession)
	auth.POST("/introspect", h.IntrospectSession, serviceAuth)
	auth.POST("/logout", h.Logout, adminAuth)
	auth.GET("/sessions", h.ListMySessions, adminAuth)
	auth.DELETE("/sessions/:id", h.RevokeMySession, adminAuth)
	auth.POST("/logout-all", h.LogoutAll, adminAuth)
}
