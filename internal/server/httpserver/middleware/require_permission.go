package middleware

import (
	"net/http"

	"github.com/khosrotabar/go-rbac-api/internal/param"
	"github.com/khosrotabar/go-rbac-api/internal/service/authorizationservice"
	"github.com/khosrotabar/go-rbac-api/pkg/errorhnd"
	"github.com/labstack/echo/v4"
)

func RequirePermission(authorizationService authorizationservice.Service, service string, resource string, action string) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			adminSession, ok := GetAdminSession(c.Request().Context())
			if !ok {
				return errorhnd.NewAPIError(http.StatusUnauthorized, "AUTH_REQUIRED", "authentication required")
			}

			userID := adminSession.UserID
			result, err := authorizationService.Authorize(c.Request().Context(), param.AuthorizeRequest{
				UserID:   &userID,
				Service:  service,
				Resource: resource,
				Action:   action,
			})
			if err != nil {
				return err
			}
			if !result.Allowed {
				return errorhnd.NewAPIError(http.StatusForbidden, "PERMISSION_DENIED", "permission denied")
			}

			return next(c)
		}
	}
}
