package rolehandler

import "github.com/labstack/echo/v4"

func (h Handler) SetRoutes(e *echo.Group, adminAuth echo.MiddlewareFunc, read echo.MiddlewareFunc, create echo.MiddlewareFunc, update echo.MiddlewareFunc, delete echo.MiddlewareFunc) {
	roles := e.Group("/roles", adminAuth)
	roles.POST("", h.CreateRole, create)
	roles.GET("", h.ListRoles, read)
	roles.GET("/lookup", h.GetRoleByName, read)
	roles.GET("/:id", h.GetRoleByID, read)
	roles.PATCH("/:id", h.UpdateRole, update)
	roles.DELETE("/:id", h.DeleteRole, delete)
}
