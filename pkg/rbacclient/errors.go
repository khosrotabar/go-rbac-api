package rbacclient

import (
	"errors"
	"fmt"
	"net/http"

	"google.golang.org/grpc/codes"
)

const (
	CodeInvalidConfig  = "INVALID_CONFIG"
	CodeHTTPError      = "HTTP_ERROR"
	CodeInvalidJSON    = "INVALID_JSON"
	CodeRequestFailed  = "REQUEST_FAILED"
	CodeGRPCError      = "GRPC_ERROR"
	CodeNetworkFailure = "NETWORK_FAILURE"
)

type Error struct {
	Code       string
	Message    string
	StatusCode int
	Err        error
}

func (e *Error) Error() string {
	if e == nil {
		return ""
	}
	if e.Err == nil {
		return fmt.Sprintf("%s: %s", e.Code, e.Message)
	}

	return fmt.Sprintf("%s: %s: %v", e.Code, e.Message, e.Err)
}

func (e *Error) Unwrap() error {
	if e == nil {
		return nil
	}

	return e.Err
}

func IsPermissionDenied(resp *AuthorizeResponse) bool {
	return resp != nil && !resp.Allowed
}

func IsUnauthorized(err error) bool {
	var sdkErr *Error
	if !errors.As(err, &sdkErr) {
		return false
	}

	return sdkErr.StatusCode == http.StatusUnauthorized ||
		sdkErr.StatusCode == http.StatusForbidden ||
		sdkErr.StatusCode == int(codes.Unauthenticated) ||
		sdkErr.StatusCode == int(codes.PermissionDenied)
}

func configError(message string) error {
	return &Error{Code: CodeInvalidConfig, Message: message}
}
