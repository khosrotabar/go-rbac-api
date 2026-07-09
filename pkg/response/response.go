package response

import "github.com/labstack/echo/v4"

type Body struct {
	Success bool   `json:"success"`
	Data    any    `json:"data,omitempty"`
	Message string `json:"message,omitempty"`
}

func Success(c echo.Context, status int, data any) error {
	return c.JSON(status, Body{
		Success: true,
		Data:    data,
	})
}

func Message(c echo.Context, status int, message string) error {
	return c.JSON(status, Body{
		Success: true,
		Message: message,
	})
}
