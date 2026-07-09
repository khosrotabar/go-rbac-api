package userrolehandler

import (
	"net/http"

	"github.com/khosrotabar/go-rbac-api/internal/param"
	"github.com/khosrotabar/go-rbac-api/internal/server/httpserver/handlerutil"
	"github.com/khosrotabar/go-rbac-api/pkg/response"
	"github.com/labstack/echo/v4"
)

func (h Handler) AssignRoleToUser(c echo.Context) error {
	userID, err := handlerutil.PathUUID(c, "user_id")
	if err != nil {
		return err
	}
	roleID, err := handlerutil.PathUUID(c, "role_id")
	if err != nil {
		return err
	}

	var req param.AssignRoleToUserRequest
	req.UserID = userID
	req.RoleID = roleID
	if err := handlerutil.BindOptional(c, &req); err != nil {
		return err
	}
	req.UserID = userID
	req.RoleID = roleID

	result, err := h.userRoleService.AssignRoleToUser(c.Request().Context(), req)
	if err != nil {
		return handlerutil.MapError(err)
	}

	return response.Success(c, http.StatusCreated, result)
}

func (h Handler) RemoveRoleFromUser(c echo.Context) error {
	userID, err := handlerutil.PathUUID(c, "user_id")
	if err != nil {
		return err
	}
	roleID, err := handlerutil.PathUUID(c, "role_id")
	if err != nil {
		return err
	}

	if err := h.userRoleService.RemoveRoleFromUser(c.Request().Context(), param.RemoveRoleFromUserRequest{
		UserID: userID,
		RoleID: roleID,
	}); err != nil {
		return handlerutil.MapError(err)
	}

	return response.Message(c, http.StatusOK, "deleted successfully")
}

func (h Handler) ListUserRoles(c echo.Context) error {
	userID, err := handlerutil.PathUUID(c, "user_id")
	if err != nil {
		return err
	}

	result, err := h.userRoleService.ListUserRoles(c.Request().Context(), userID)
	if err != nil {
		return handlerutil.MapError(err)
	}

	return response.Success(c, http.StatusOK, result)
}
