package rolepermissionhandler

import (
	"net/http"

	"github.com/khosrotabar/go-rbac-api/internal/param"
	"github.com/khosrotabar/go-rbac-api/internal/server/httpserver/handlerutil"
	"github.com/khosrotabar/go-rbac-api/pkg/response"
	"github.com/labstack/echo/v4"
)

func (h Handler) AssignPermissionToRole(c echo.Context) error {
	roleID, err := handlerutil.PathUUID(c, "role_id")
	if err != nil {
		return err
	}
	permissionID, err := handlerutil.PathUUID(c, "permission_id")
	if err != nil {
		return err
	}

	var req param.AssignPermissionToRoleRequest
	req.RoleID = roleID
	req.PermissionID = permissionID
	if err := handlerutil.BindOptional(c, &req); err != nil {
		return err
	}
	req.RoleID = roleID
	req.PermissionID = permissionID

	result, err := h.rolePermissionService.AssignPermissionToRole(c.Request().Context(), req)
	if err != nil {
		return handlerutil.MapError(err)
	}

	return response.Success(c, http.StatusCreated, result)
}

func (h Handler) RemovePermissionFromRole(c echo.Context) error {
	roleID, err := handlerutil.PathUUID(c, "role_id")
	if err != nil {
		return err
	}
	permissionID, err := handlerutil.PathUUID(c, "permission_id")
	if err != nil {
		return err
	}

	if err := h.rolePermissionService.RemovePermissionFromRole(c.Request().Context(), param.RemovePermissionFromRoleRequest{
		RoleID:       roleID,
		PermissionID: permissionID,
	}); err != nil {
		return handlerutil.MapError(err)
	}

	return response.Message(c, http.StatusOK, "deleted successfully")
}

func (h Handler) ListRolePermissions(c echo.Context) error {
	roleID, err := handlerutil.PathUUID(c, "role_id")
	if err != nil {
		return err
	}

	result, err := h.rolePermissionService.ListRolePermissions(c.Request().Context(), roleID)
	if err != nil {
		return handlerutil.MapError(err)
	}

	return response.Success(c, http.StatusOK, result)
}
