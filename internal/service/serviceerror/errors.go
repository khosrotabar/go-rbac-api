package serviceerror

import "fmt"

const (
	ErrNotFound           = "NOT_FOUND"
	ErrValidation         = "VALIDATION"
	ErrConflict           = "CONFLICT"
	ErrForbidden          = "FORBIDDEN"
	ErrSystemProtected    = "SYSTEM_PROTECTED"
	ErrInactiveUser       = "INACTIVE_USER"
	ErrInactiveRole       = "INACTIVE_ROLE"
	ErrInactivePermission = "INACTIVE_PERMISSION"
	ErrAuthInvalid        = "AUTH_INVALID"
	ErrAccessExpired      = "ACCESS_SESSION_EXPIRED"
	ErrSessionExpired     = "SESSION_EXPIRED"
	ErrRefreshExpired     = "REFRESH_SESSION_EXPIRED"
)

type Error struct {
	Code    string
	Message string
	Err     error
}

func (e Error) Error() string {
	if e.Err == nil {
		return fmt.Sprintf("%s: %s", e.Code, e.Message)
	}

	return fmt.Sprintf("%s: %s: %v", e.Code, e.Message, e.Err)
}

func (e Error) Unwrap() error {
	return e.Err
}

func NewValidation(message string, err error) error {
	return Error{Code: ErrValidation, Message: message, Err: err}
}

func NewNotFound(message string, err error) error {
	return Error{Code: ErrNotFound, Message: message, Err: err}
}

func NewConflict(message string, err error) error {
	return Error{Code: ErrConflict, Message: message, Err: err}
}

func NewForbidden(message string, err error) error {
	return Error{Code: ErrForbidden, Message: message, Err: err}
}

func NewSystemProtected(message string, err error) error {
	return Error{Code: ErrSystemProtected, Message: message, Err: err}
}

func NewAuthInvalid(message string, err error) error {
	return Error{Code: ErrAuthInvalid, Message: message, Err: err}
}

func NewAccessExpired(message string, err error) error {
	return Error{Code: ErrAccessExpired, Message: message, Err: err}
}

func NewSessionExpired(message string, err error) error {
	return Error{Code: ErrSessionExpired, Message: message, Err: err}
}

func NewRefreshExpired(message string, err error) error {
	return Error{Code: ErrRefreshExpired, Message: message, Err: err}
}
