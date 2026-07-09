package httpserver

import (
	"errors"
	"net/http"

	"github.com/khosrotabar/go-rbac-api/pkg/errorhnd"
	"github.com/khosrotabar/go-rbac-api/pkg/logger"
	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
)

type validationError interface {
	ValidationErrors() []string
}

func ErrorHandler(err error, c echo.Context) {
	if c.Response().Committed {
		return
	}

	apiErr := normalizeError(err)
	status := apiErr.HTTPStatus
	if status == 0 {
		status = http.StatusInternalServerError
	}

	log := logger.LoggerWithContext(c.Request().Context())
	if status >= http.StatusInternalServerError {
		log.Error("request failed", zap.Error(err), zap.String("error_code", apiErr.Code))
	} else {
		log.Warn("request failed", zap.Error(err), zap.String("error_code", apiErr.Code))
	}

	if writeErr := c.JSON(status, errorhnd.FromContext(c.Request().Context(), apiErr)); writeErr != nil {
		logger.LoggerWithContext(c.Request().Context()).Error("failed to write error response", zap.Error(writeErr))
	}
}

func normalizeError(err error) *errorhnd.APIError {
	var apiErr *errorhnd.APIError
	if errors.As(err, &apiErr) {
		return apiErr
	}

	var validation validationError
	if errors.As(err, &validation) {
		return errorhnd.ValidationError("validation failed", validation.ValidationErrors()...)
	}

	var echoErr *echo.HTTPError
	if errors.As(err, &echoErr) {
		message := http.StatusText(echoErr.Code)
		if echoErr.Code < http.StatusInternalServerError {
			if msg, ok := echoErr.Message.(string); ok && msg != "" {
				message = msg
			}
		}

		return errorhnd.New(httpErrorCode(echoErr.Code), message, echoErr.Code)
	}

	return errorhnd.InternalServerError()
}

func httpErrorCode(status int) string {
	switch status {
	case http.StatusBadRequest:
		return "BAD_REQUEST"
	case http.StatusUnauthorized:
		return "UNAUTHORIZED"
	case http.StatusForbidden:
		return "FORBIDDEN"
	case http.StatusNotFound:
		return "NOT_FOUND"
	case http.StatusMethodNotAllowed:
		return "METHOD_NOT_ALLOWED"
	case http.StatusConflict:
		return "CONFLICT"
	case http.StatusUnprocessableEntity:
		return "VALIDATION_ERROR"
	default:
		if status >= http.StatusInternalServerError {
			return "INTERNAL_SERVER_ERROR"
		}
		return "HTTP_ERROR"
	}
}
