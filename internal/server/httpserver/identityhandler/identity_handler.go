package identityhandler

import (
	"net/http"

	"github.com/khosrotabar/go-rbac-api/internal/param"
	"github.com/khosrotabar/go-rbac-api/internal/server/httpserver/handlerutil"
	"github.com/khosrotabar/go-rbac-api/pkg/response"
	"github.com/khosrotabar/go-rbac-api/pkg/validator"
	"github.com/labstack/echo/v4"
)

func (h Handler) SyncIdentity(c echo.Context) error {
	var req param.SyncIdentityRequest
	if err := handlerutil.Bind(c, &req); err != nil {
		return err
	}

	req.IdentityProvider = validator.NormalizeKey(req.IdentityProvider)
	req.Subject = validator.Trim(req.Subject)
	req.Email = validator.NormalizeKey(req.Email)
	req.Username = validator.Trim(req.Username)
	req.FirstName = validator.Trim(req.FirstName)
	req.LastName = validator.Trim(req.LastName)

	if err := validator.RequiredString(req.IdentityProvider, "identity_provider"); err != nil {
		return handlerutil.ValidationError(err)
	}
	if err := validator.Slug(req.IdentityProvider, "identity_provider"); err != nil {
		return handlerutil.ValidationError(err)
	}
	if err := validator.RequiredString(req.Subject, "subject"); err != nil {
		return handlerutil.ValidationError(err)
	}
	if err := validator.RequiredString(req.Email, "email"); err != nil {
		return handlerutil.ValidationError(err)
	}
	if err := validator.Email(req.Email); err != nil {
		return handlerutil.ValidationError(err)
	}

	result, err := h.identityService.SyncIdentity(c.Request().Context(), req)
	if err != nil {
		return handlerutil.MapError(err)
	}

	return response.Success(c, http.StatusOK, result)
}
