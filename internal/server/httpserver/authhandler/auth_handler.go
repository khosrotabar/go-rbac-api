package authhandler

import (
	"net/http"

	"github.com/khosrotabar/go-rbac-api/internal/param"
	"github.com/khosrotabar/go-rbac-api/internal/server/httpserver/handlerutil"
	"github.com/khosrotabar/go-rbac-api/internal/server/httpserver/middleware"
	"github.com/khosrotabar/go-rbac-api/pkg/errorhnd"
	"github.com/khosrotabar/go-rbac-api/pkg/response"
	"github.com/khosrotabar/go-rbac-api/pkg/validator"
	"github.com/labstack/echo/v4"
)

func (h Handler) Login(c echo.Context) error {
	var req param.LoginRequest
	if err := handlerutil.Bind(c, &req); err != nil {
		return err
	}

	req.Email = validator.NormalizeKey(req.Email)
	req.Password = validator.Trim(req.Password)
	req.IPAddress = c.RealIP()
	req.UserAgent = c.Request().UserAgent()

	if err := validator.RequiredString(req.Email, "email"); err != nil {
		return handlerutil.ValidationError(err)
	}
	if err := validator.Email(req.Email); err != nil {
		return handlerutil.ValidationError(err)
	}
	if err := validator.RequiredString(req.Password, "password"); err != nil {
		return handlerutil.ValidationError(err)
	}

	result, err := h.authService.Login(c.Request().Context(), req)
	if err != nil {
		return handlerutil.MapError(err)
	}

	return response.Success(c, http.StatusOK, result)
}

func (h Handler) RefreshSession(c echo.Context) error {
	session := validator.Trim(c.Request().Header.Get("Authorization"))
	if session == "" {
		return errorhnd.NewAPIError(http.StatusUnauthorized, "AUTH_REQUIRED", "authentication required")
	}

	req := param.RefreshSessionRequest{
		Session:   session,
		IPAddress: c.RealIP(),
		UserAgent: c.Request().UserAgent(),
	}

	result, err := h.authService.RefreshSession(c.Request().Context(), req)
	if err != nil {
		return handlerutil.MapError(err)
	}

	return response.Success(c, http.StatusOK, result)
}

func (h Handler) IntrospectSession(c echo.Context) error {
	session := validator.Trim(c.Request().Header.Get("X-User-Session"))
	if session == "" {
		return errorhnd.NewAPIError(http.StatusUnauthorized, "AUTH_REQUIRED", "authentication required")
	}

	result, err := h.authService.IntrospectSession(c.Request().Context(), param.IntrospectSessionRequest{
		Session: session,
	})
	if err != nil {
		return handlerutil.MapError(err)
	}

	return response.Success(c, http.StatusOK, result)
}

func (h Handler) Logout(c echo.Context) error {
	adminSession, ok := middleware.GetAdminSession(c.Request().Context())
	if !ok {
		return errorhnd.NewAPIError(http.StatusUnauthorized, "AUTH_REQUIRED", "authentication required")
	}

	if err := h.authService.Logout(c.Request().Context(), param.LogoutRequest{SessionID: adminSession.SessionID}); err != nil {
		return handlerutil.MapError(err)
	}

	return response.Message(c, http.StatusOK, "logged out successfully")
}

func (h Handler) ListMySessions(c echo.Context) error {
	adminSession, ok := middleware.GetAdminSession(c.Request().Context())
	if !ok {
		return errorhnd.NewAPIError(http.StatusUnauthorized, "AUTH_REQUIRED", "authentication required")
	}

	limit, offset, err := handlerutil.QueryPagination(c)
	if err != nil {
		return err
	}

	result, err := h.authService.ListMySessions(c.Request().Context(), param.ListMySessionsRequest{
		UserID: adminSession.UserID,
		Limit:  limit,
		Offset: offset,
	})
	if err != nil {
		return handlerutil.MapError(err)
	}

	return response.Success(c, http.StatusOK, result)
}

func (h Handler) RevokeMySession(c echo.Context) error {
	adminSession, ok := middleware.GetAdminSession(c.Request().Context())
	if !ok {
		return errorhnd.NewAPIError(http.StatusUnauthorized, "AUTH_REQUIRED", "authentication required")
	}

	sessionID, err := handlerutil.PathUUID(c, "id")
	if err != nil {
		return err
	}

	if err := h.authService.RevokeMySession(c.Request().Context(), param.RevokeSessionRequest{
		UserID:    adminSession.UserID,
		SessionID: sessionID,
	}); err != nil {
		return handlerutil.MapError(err)
	}

	return response.Message(c, http.StatusOK, "session revoked successfully")
}

func (h Handler) LogoutAll(c echo.Context) error {
	adminSession, ok := middleware.GetAdminSession(c.Request().Context())
	if !ok {
		return errorhnd.NewAPIError(http.StatusUnauthorized, "AUTH_REQUIRED", "authentication required")
	}

	var req param.LogoutAllRequest
	if err := handlerutil.BindOptional(c, &req); err != nil {
		return err
	}
	req.UserID = adminSession.UserID
	req.CurrentSessionID = adminSession.SessionID

	if err := h.authService.LogoutAll(c.Request().Context(), req); err != nil {
		return handlerutil.MapError(err)
	}

	return response.Message(c, http.StatusOK, "logged out successfully")
}
