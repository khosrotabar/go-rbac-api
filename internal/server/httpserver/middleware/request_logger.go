package middleware

import (
	"errors"
	"net/http"
	"time"

	"github.com/khosrotabar/go-rbac-api/pkg/errorhnd"
	"github.com/khosrotabar/go-rbac-api/pkg/logger"
	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
)

func RequestLogger() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			start := time.Now()
			err := next(c)
			latency := time.Since(start)

			req := c.Request()
			res := c.Response()
			status := responseStatus(res.Status, err)

			logger.LoggerWithContext(req.Context()).Info("http request completed",
				zap.String("method", req.Method),
				zap.String("path", routePath(c)),
				zap.Int("status", status),
				zap.Float64("latency_ms", float64(latency.Microseconds())/1000),
				zap.String("client_ip", c.RealIP()),
				zap.String("user_agent", req.UserAgent()),
			)

			return err
		}
	}
}

func responseStatus(current int, err error) int {
	if current > 0 {
		return current
	}

	if err == nil {
		return http.StatusOK
	}

	var httpErr *echo.HTTPError
	if errors.As(err, &httpErr) {
		return httpErr.Code
	}

	var apiErr *errorhnd.APIError
	if errors.As(err, &apiErr) && apiErr.HTTPStatus > 0 {
		return apiErr.HTTPStatus
	}

	return http.StatusInternalServerError
}

func routePath(c echo.Context) string {
	path := c.Path()
	if path == "" {
		return "unknown"
	}

	return path
}
