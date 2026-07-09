package middleware

import (
	"errors"
	"net/http"

	"github.com/khosrotabar/go-rbac-api/internal/auditctx"
	"github.com/khosrotabar/go-rbac-api/internal/service/authservice"
	"github.com/khosrotabar/go-rbac-api/internal/service/serviceerror"
	"github.com/khosrotabar/go-rbac-api/pkg/errorhnd"
	"github.com/khosrotabar/go-rbac-api/pkg/validator"
	"github.com/labstack/echo/v4"
)

func AdminAuth(authService authservice.Service) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			plainSession := validator.Trim(c.Request().Header.Get("Authorization"))
			if plainSession == "" {
				return errorhnd.NewAPIError(http.StatusUnauthorized, "AUTH_REQUIRED", "authentication required")
			}

			adminSession, err := authService.AuthenticateSession(c.Request().Context(), plainSession)
			if err != nil {
				return adminAuthError(err)
			}

			ctx := SetAdminSession(c.Request().Context(), *adminSession)
			c.SetRequest(c.Request().WithContext(ctx))

			actor := requestAuditActorFields(c)
			actor.Type = auditctx.ActorTypeAdminUser
			actor.UserID = &adminSession.UserID
			actor.Email = adminSession.Email
			actor.Username = adminSession.Username
			withAuditActor(c, actor)

			return next(c)
		}
	}
}

func adminAuthError(err error) error {
	var svcErr serviceerror.Error
	if !errors.As(err, &svcErr) {
		return errorhnd.NewAPIError(http.StatusUnauthorized, "AUTH_INVALID", "invalid session")
	}

	switch svcErr.Code {
	case serviceerror.ErrAccessExpired:
		return errorhnd.NewAPIError(http.StatusUnauthorized, "ACCESS_SESSION_EXPIRED", "access session expired")
	case serviceerror.ErrSessionExpired:
		return errorhnd.NewAPIError(http.StatusUnauthorized, "SESSION_EXPIRED", "session expired, login required")
	case serviceerror.ErrAuthInvalid:
		return errorhnd.NewAPIError(http.StatusUnauthorized, "AUTH_INVALID", "invalid session")
	default:
		return errorhnd.NewAPIError(http.StatusUnauthorized, "AUTH_INVALID", "invalid session")
	}
}
