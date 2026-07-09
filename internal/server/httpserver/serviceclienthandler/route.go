package serviceclienthandler

import "github.com/labstack/echo/v4"

func (h Handler) SetRoutes(e *echo.Group, adminAuth echo.MiddlewareFunc, read echo.MiddlewareFunc, create echo.MiddlewareFunc, delete echo.MiddlewareFunc) {
	serviceClients := e.Group("/service-clients", adminAuth)
	serviceClients.POST("", h.CreateServiceClient, create)
	serviceClients.GET("", h.ListServiceClients, read)
	serviceClients.GET("/:id", h.GetServiceClientByID, read)
	serviceClients.DELETE("/:id", h.DeleteServiceClient, delete)
}
