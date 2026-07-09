package errorhnd

import "fmt"

type APIError struct {
	Code       string   `json:"code"`
	Message    string   `json:"message"`
	HTTPStatus int      `json:"-"`
	Details    []string `json:"details,omitempty"`
}

func (e *APIError) Error() string {
	if e == nil {
		return ""
	}

	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

func New(code, message string, httpStatus int, details ...string) *APIError {
	return &APIError{
		Code:       code,
		Message:    message,
		HTTPStatus: httpStatus,
		Details:    details,
	}
}

func NewAPIError(httpStatus int, code string, message string, details ...string) *APIError {
	return New(code, message, httpStatus, details...)
}
