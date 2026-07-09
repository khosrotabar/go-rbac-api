package audithandler

import "github.com/labstack/echo/v4"

func (h Handler) SetRoutes(e *echo.Group, adminAuth echo.MiddlewareFunc, read echo.MiddlewareFunc) {
	auditLogs := e.Group("/audit-logs", adminAuth)
	auditLogs.GET("", h.ListAuditLogs, read)
	auditLogs.GET("/:id", h.GetAuditLogByID, read)
}
