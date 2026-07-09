package middleware

import (
	"github.com/khosrotabar/go-rbac-api/internal/auditctx"
	"github.com/khosrotabar/go-rbac-api/pkg/logger"
	"github.com/labstack/echo/v4"
	"go.opentelemetry.io/otel/trace"
)

func requestAuditActorFields(c echo.Context) auditctx.Actor {
	req := c.Request()
	actor := auditctx.Actor{
		RequestID: logger.RequestIDFromContext(req.Context()),
		IPAddress: c.RealIP(),
		UserAgent: req.UserAgent(),
	}
	if actor.RequestID == "-" {
		actor.RequestID = req.Header.Get(echo.HeaderXRequestID)
	}
	spanContext := trace.SpanContextFromContext(req.Context())
	if spanContext.IsValid() {
		actor.TraceID = spanContext.TraceID().String()
		actor.SpanID = spanContext.SpanID().String()
	}

	return actor
}

func withAuditActor(c echo.Context, actor auditctx.Actor) {
	req := c.Request()
	ctx := auditctx.WithActor(req.Context(), actor)
	c.SetRequest(req.WithContext(ctx))
}
