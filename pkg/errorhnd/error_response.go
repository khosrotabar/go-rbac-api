package errorhnd

import (
	"context"
	"net/http"
	"time"

	"github.com/khosrotabar/go-rbac-api/pkg/logger"
	"go.opentelemetry.io/otel/trace"
)

type Response struct {
	Success bool      `json:"success"`
	Error   ErrorBody `json:"error"`
}

type ErrorBody struct {
	Code      string   `json:"code"`
	Message   string   `json:"message"`
	Details   []string `json:"details,omitempty"`
	TraceID   string   `json:"trace_id"`
	RequestID string   `json:"request_id"`
	Timestamp string   `json:"timestamp"`
}

func InternalServerError(details ...string) *APIError {
	return New("INTERNAL_SERVER_ERROR", "internal server error", http.StatusInternalServerError, details...)
}

func ValidationError(message string, details ...string) *APIError {
	return New("VALIDATION_ERROR", message, http.StatusBadRequest, details...)
}

func NotFound(message string) *APIError {
	return New("NOT_FOUND", message, http.StatusNotFound)
}

func FromContext(ctx context.Context, apiErr *APIError) Response {
	traceID := "-"
	if spanContext := trace.SpanContextFromContext(ctx); spanContext.IsValid() {
		traceID = spanContext.TraceID().String()
	}

	return Response{
		Success: false,
		Error: ErrorBody{
			Code:      apiErr.Code,
			Message:   apiErr.Message,
			Details:   apiErr.Details,
			TraceID:   traceID,
			RequestID: logger.RequestIDFromContext(ctx),
			Timestamp: time.Now().UTC().Format(time.RFC3339),
		},
	}
}
