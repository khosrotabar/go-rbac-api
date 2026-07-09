package rolepermissionhandler

import "github.com/labstack/echo/v4"

func (h Handler) SetRoutes(e *echo.Group, adminAuth echo.MiddlewareFunc, read echo.MiddlewareFunc, assign echo.MiddlewareFunc, remove echo.MiddlewareFunc) {
	e.POST("/roles/:role_id/permissions/:permission_id", h.AssignPermissionToRole, adminAuth, assign)
	e.DELETE("/roles/:role_id/permissions/:permission_id", h.RemovePermissionFromRole, adminAuth, remove)
	e.GET("/roles/:role_id/permissions", h.ListRolePermissions, adminAuth, read)
}
