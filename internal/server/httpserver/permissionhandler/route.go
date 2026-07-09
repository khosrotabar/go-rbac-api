package permissionhandler

import "github.com/labstack/echo/v4"

func (h Handler) SetRoutes(e *echo.Group, adminAuth echo.MiddlewareFunc, read echo.MiddlewareFunc, create echo.MiddlewareFunc, update echo.MiddlewareFunc, delete echo.MiddlewareFunc) {
	permissions := e.Group("/permissions", adminAuth)
	permissions.POST("", h.CreatePermission, create)
	permissions.GET("", h.ListPermissions, read)
	permissions.GET("/lookup", h.GetPermissionByParts, read)
	permissions.GET("/by-name", h.GetPermissionByName, read)
	permissions.GET("/:id", h.GetPermissionByID, read)
	permissions.PATCH("/:id", h.UpdatePermission, update)
	permissions.DELETE("/:id", h.DeletePermission, delete)
}
