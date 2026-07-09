package authorizationhandler

import "github.com/labstack/echo/v4"

func (h Handler) SetRoutes(e *echo.Group, middleware ...echo.MiddlewareFunc) {
	e.POST("/authorize", h.Authorize, middleware...)
}
