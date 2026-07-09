package middleware

import (
	"net/http"
	"runtime/debug"

	"github.com/khosrotabar/go-rbac-api/pkg/errorhnd"
	"github.com/khosrotabar/go-rbac-api/pkg/logger"
	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
)

func Recover() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) (err error) {
			defer func() {
				if recovered := recover(); recovered != nil {
					logger.LoggerWithContext(c.Request().Context()).Error("panic recovered",
						zap.Any("panic", recovered),
						zap.ByteString("stacktrace", debug.Stack()),
					)

					if !c.Response().Committed {
						apiErr := errorhnd.InternalServerError()
						err = c.JSON(http.StatusInternalServerError, errorhnd.FromContext(c.Request().Context(), apiErr))
					}
				}
			}()

			return next(c)
		}
	}
}
