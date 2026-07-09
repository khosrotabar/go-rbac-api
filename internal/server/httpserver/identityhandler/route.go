package identityhandler

import "github.com/labstack/echo/v4"

func (h Handler) SetRoutes(e *echo.Group, middleware ...echo.MiddlewareFunc) {
	identities := e.Group("/identities")
	// Protected by service-to-service authentication.
	// TODO: Future improvement: add API key rotation, mTLS, or trusted service JWT support.
	identities.POST("/sync", h.SyncIdentity, middleware...)
}
