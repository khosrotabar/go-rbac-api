package handlerutil

import (
	"errors"
	"net/http"

	"github.com/khosrotabar/go-rbac-api/internal/service/serviceerror"
	"github.com/khosrotabar/go-rbac-api/pkg/errorhnd"
)

func ValidationError(err error) error {
	return errorhnd.NewAPIError(http.StatusBadRequest, "VALIDATION_ERROR", "validation failed", err.Error())
}

func InvalidRequestBody(err error) error {
	return errorhnd.NewAPIError(http.StatusBadRequest, "INVALID_REQUEST_BODY", "invalid request body", err.Error())
}

func MapError(err error) error {
	var svcErr serviceerror.Error
	if errors.As(err, &svcErr) {
		status, code := serviceErrorStatusAndCode(svcErr.Code)
		if svcErr.Err == nil {
			return errorhnd.NewAPIError(status, code, svcErr.Message)
		}

		return errorhnd.NewAPIError(status, code, svcErr.Message, svcErr.Err.Error())
	}

	return errorhnd.NewAPIError(http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", "internal server error")
}

func serviceErrorStatusAndCode(code string) (int, string) {
	switch code {
	case serviceerror.ErrValidation:
		return http.StatusBadRequest, "VALIDATION_ERROR"
	case serviceerror.ErrNotFound:
		return http.StatusNotFound, "NOT_FOUND"
	case serviceerror.ErrConflict:
		return http.StatusConflict, "CONFLICT"
	case serviceerror.ErrForbidden:
		return http.StatusForbidden, "FORBIDDEN"
	case serviceerror.ErrSystemProtected:
		return http.StatusForbidden, "SYSTEM_PROTECTED"
	case serviceerror.ErrInactiveUser:
		return http.StatusForbidden, "INACTIVE_USER"
	case serviceerror.ErrInactiveRole:
		return http.StatusForbidden, "INACTIVE_ROLE"
	case serviceerror.ErrInactivePermission:
		return http.StatusForbidden, "INACTIVE_PERMISSION"
	case serviceerror.ErrAuthInvalid:
		return http.StatusUnauthorized, "AUTH_INVALID"
	case serviceerror.ErrAccessExpired:
		return http.StatusUnauthorized, "ACCESS_SESSION_EXPIRED"
	case serviceerror.ErrSessionExpired:
		return http.StatusUnauthorized, "SESSION_EXPIRED"
	case serviceerror.ErrRefreshExpired:
		return http.StatusUnauthorized, "REFRESH_SESSION_EXPIRED"
	default:
		return http.StatusInternalServerError, "INTERNAL_SERVER_ERROR"
	}
}
