package middleware

import (
	"time"

	"github.com/khosrotabar/go-rbac-api/pkg/metrics"
	"github.com/labstack/echo/v4"
)

func Metrics() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			start := time.Now()
			err := next(c)

			status := responseStatus(c.Response().Status, err)

			metrics.ObserveHTTPRequest(c.Request().Method, routePath(c), status, time.Since(start).Seconds())
			return err
		}
	}
}
