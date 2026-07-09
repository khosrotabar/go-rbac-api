package middleware

import (
	"crypto/rand"
	"encoding/hex"

	"github.com/khosrotabar/go-rbac-api/pkg/logger"
	"github.com/labstack/echo/v4"
)

const requestIDHeader = "X-Request-ID"

func RequestID() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			requestID := c.Request().Header.Get(requestIDHeader)
			if requestID == "" {
				requestID = newRequestID()
			}

			c.Response().Header().Set(requestIDHeader, requestID)
			ctx := logger.ContextWithRequestID(c.Request().Context(), requestID)
			c.SetRequest(c.Request().WithContext(ctx))

			return next(c)
		}
	}
}

func newRequestID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "request-id-unavailable"
	}

	return hex.EncodeToString(b[:])
}
