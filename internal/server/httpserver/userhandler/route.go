package userhandler

import "github.com/labstack/echo/v4"

func (h Handler) SetRoutes(e *echo.Group, adminAuth echo.MiddlewareFunc, read echo.MiddlewareFunc, create echo.MiddlewareFunc, update echo.MiddlewareFunc, delete echo.MiddlewareFunc) {
	users := e.Group("/users", adminAuth)
	users.POST("", h.CreateUser, create)
	users.GET("", h.ListUsers, read)
	users.GET("/:id", h.GetUserByID, read)
	users.PATCH("/:id", h.UpdateUser, update)
	users.DELETE("/:id", h.DeleteUser, delete)
}
