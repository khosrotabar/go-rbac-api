package middleware

import (
	"net/http"

	"github.com/khosrotabar/go-rbac-api/internal/auditctx"
	"github.com/khosrotabar/go-rbac-api/internal/service/serviceclientservice"
	"github.com/khosrotabar/go-rbac-api/pkg/errorhnd"
	"github.com/khosrotabar/go-rbac-api/pkg/validator"
	"github.com/labstack/echo/v4"
)

func ServiceAuth(serviceClientService serviceclientservice.Service) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			serviceName := validator.Trim(c.Request().Header.Get("X-Service-Name"))
			serviceKey := validator.Trim(c.Request().Header.Get("X-Service-Key"))
			if serviceName == "" || serviceKey == "" {
				return errorhnd.NewAPIError(
					http.StatusUnauthorized,
					"SERVICE_AUTH_REQUIRED",
					"service authentication required",
				)
			}

			client, err := serviceClientService.Authenticate(c.Request().Context(), serviceName, serviceKey)
			if err != nil {
				return errorhnd.NewAPIError(
					http.StatusUnauthorized,
					"SERVICE_AUTH_INVALID",
					"invalid service credentials",
				)
			}

			ctx := SetServiceClient(c.Request().Context(), *client)
			c.SetRequest(c.Request().WithContext(ctx))

			actor := requestAuditActorFields(c)
			actor.Type = auditctx.ActorTypeServiceClient
			actor.ServiceClientID = &client.ID
			actor.ServiceClientName = client.Name
			withAuditActor(c, actor)

			return next(c)
		}
	}
}
