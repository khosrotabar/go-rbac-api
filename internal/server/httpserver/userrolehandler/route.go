package userrolehandler

import "github.com/labstack/echo/v4"

func (h Handler) SetRoutes(e *echo.Group, adminAuth echo.MiddlewareFunc, read echo.MiddlewareFunc, assign echo.MiddlewareFunc, remove echo.MiddlewareFunc) {
	e.POST("/users/:user_id/roles/:role_id", h.AssignRoleToUser, adminAuth, assign)
	e.DELETE("/users/:user_id/roles/:role_id", h.RemoveRoleFromUser, adminAuth, remove)
	e.GET("/users/:user_id/roles", h.ListUserRoles, adminAuth, read)
}
