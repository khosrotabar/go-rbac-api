package handlerutil

import (
	"errors"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/khosrotabar/go-rbac-api/pkg/logger"
	"github.com/khosrotabar/go-rbac-api/pkg/validator"
	"github.com/labstack/echo/v4"
	"go.opentelemetry.io/otel/trace"
)

func Bind(c echo.Context, dst any) error {
	if err := c.Bind(dst); err != nil {
		return InvalidRequestBody(err)
	}

	return nil
}

func BindOptional(c echo.Context, dst any) error {
	if c.Request().Body == nil || c.Request().ContentLength == 0 {
		return nil
	}

	return Bind(c, dst)
}

func PathUUID(c echo.Context, name string) (uuid.UUID, error) {
	id, err := validator.ParseUUID(c.Param(name), name)
	if err != nil {
		return uuid.Nil, ValidationError(err)
	}

	return id, nil
}

func OptionalQueryUUID(c echo.Context, name string) (*uuid.UUID, error) {
	value := validator.Trim(c.QueryParam(name))
	if value == "" {
		return nil, nil
	}

	id, err := validator.ParseUUID(value, name)
	if err != nil {
		return nil, ValidationError(err)
	}

	return &id, nil
}

func OptionalQueryBool(c echo.Context, name string) (*bool, error) {
	value := validator.Trim(c.QueryParam(name))
	if value == "" {
		return nil, nil
	}

	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return nil, ValidationError(errors.New(name + " is invalid"))
	}

	return &parsed, nil
}

func OptionalQueryTime(c echo.Context, name string) (*time.Time, error) {
	value := validator.Trim(c.QueryParam(name))
	if value == "" {
		return nil, nil
	}

	parsed, err := time.Parse(time.RFC3339, value)
	if err != nil {
		return nil, ValidationError(errors.New(name + " is invalid"))
	}

	return &parsed, nil
}

func QueryPagination(c echo.Context) (int, int, error) {
	limit, err := queryInt(c, "limit")
	if err != nil {
		return 0, 0, ValidationError(err)
	}

	offset, err := queryInt(c, "offset")
	if err != nil {
		return 0, 0, ValidationError(err)
	}

	limit, offset = validator.Pagination(limit, offset)
	return limit, offset, nil
}

func RequestID(c echo.Context) string {
	requestID := logger.RequestIDFromContext(c.Request().Context())
	if requestID != "-" {
		return requestID
	}

	if header := validator.Trim(c.Request().Header.Get("X-Request-ID")); header != "" {
		return header
	}

	return ""
}

func TraceIDs(c echo.Context) (string, string) {
	spanContext := trace.SpanContextFromContext(c.Request().Context())
	if !spanContext.IsValid() {
		return "", ""
	}

	return spanContext.TraceID().String(), spanContext.SpanID().String()
}

func queryInt(c echo.Context, name string) (int, error) {
	value := validator.Trim(c.QueryParam(name))
	if value == "" {
		return 0, nil
	}

	parsed, err := strconv.Atoi(value)
	if err != nil {
		return 0, errors.New(name + " is invalid")
	}

	return parsed, nil
}
