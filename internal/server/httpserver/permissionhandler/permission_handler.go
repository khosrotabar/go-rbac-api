package permissionhandler

import (
	"net/http"

	"github.com/khosrotabar/go-rbac-api/internal/param"
	"github.com/khosrotabar/go-rbac-api/internal/server/httpserver/handlerutil"
	"github.com/khosrotabar/go-rbac-api/pkg/response"
	"github.com/khosrotabar/go-rbac-api/pkg/validator"
	"github.com/labstack/echo/v4"
)

func (h Handler) CreatePermission(c echo.Context) error {
	var req param.CreatePermissionRequest
	if err := handlerutil.Bind(c, &req); err != nil {
		return err
	}

	req.Service = validator.NormalizeKey(req.Service)
	if req.Service == "" {
		req.Service = "global"
	}
	req.Resource = validator.NormalizeKey(req.Resource)
	req.Action = validator.NormalizeKey(req.Action)
	req.DisplayName = validator.Trim(req.DisplayName)
	req.Description = validator.Trim(req.Description)

	if err := validator.Slug(req.Service, "service"); err != nil {
		return handlerutil.ValidationError(err)
	}
	if err := validator.Slug(req.Resource, "resource"); err != nil {
		return handlerutil.ValidationError(err)
	}
	if err := validator.Slug(req.Action, "action"); err != nil {
		return handlerutil.ValidationError(err)
	}

	result, err := h.permissionService.CreatePermission(c.Request().Context(), req)
	if err != nil {
		return handlerutil.MapError(err)
	}

	return response.Success(c, http.StatusCreated, result)
}

func (h Handler) GetPermissionByID(c echo.Context) error {
	id, err := handlerutil.PathUUID(c, "id")
	if err != nil {
		return err
	}

	result, err := h.permissionService.GetPermissionByID(c.Request().Context(), id)
	if err != nil {
		return handlerutil.MapError(err)
	}

	return response.Success(c, http.StatusOK, result)
}

func (h Handler) GetPermissionByName(c echo.Context) error {
	name := validator.Trim(c.QueryParam("name"))
	if err := validator.RequiredString(name, "name"); err != nil {
		return handlerutil.ValidationError(err)
	}

	result, err := h.permissionService.GetPermissionByName(c.Request().Context(), name)
	if err != nil {
		return handlerutil.MapError(err)
	}

	return response.Success(c, http.StatusOK, result)
}

func (h Handler) GetPermissionByParts(c echo.Context) error {
	service := validator.NormalizeKey(c.QueryParam("service"))
	if service == "" {
		service = "global"
	}
	resource := validator.NormalizeKey(c.QueryParam("resource"))
	action := validator.NormalizeKey(c.QueryParam("action"))

	if err := validator.Slug(service, "service"); err != nil {
		return handlerutil.ValidationError(err)
	}
	if err := validator.Slug(resource, "resource"); err != nil {
		return handlerutil.ValidationError(err)
	}
	if err := validator.Slug(action, "action"); err != nil {
		return handlerutil.ValidationError(err)
	}

	result, err := h.permissionService.GetPermissionByParts(c.Request().Context(), service, resource, action)
	if err != nil {
		return handlerutil.MapError(err)
	}

	return response.Success(c, http.StatusOK, result)
}

func (h Handler) ListPermissions(c echo.Context) error {
	isActive, err := handlerutil.OptionalQueryBool(c, "is_active")
	if err != nil {
		return err
	}
	isSystem, err := handlerutil.OptionalQueryBool(c, "is_system")
	if err != nil {
		return err
	}
	limit, offset, err := handlerutil.QueryPagination(c)
	if err != nil {
		return err
	}

	service := validator.NormalizeKey(c.QueryParam("service"))
	resource := validator.NormalizeKey(c.QueryParam("resource"))
	action := validator.NormalizeKey(c.QueryParam("action"))
	if err := validator.OptionalSlug(service, "service"); err != nil {
		return handlerutil.ValidationError(err)
	}
	if err := validator.OptionalSlug(resource, "resource"); err != nil {
		return handlerutil.ValidationError(err)
	}
	if err := validator.OptionalSlug(action, "action"); err != nil {
		return handlerutil.ValidationError(err)
	}

	req := param.ListPermissionsRequest{
		Search:   validator.Trim(c.QueryParam("search")),
		Service:  service,
		Resource: resource,
		Action:   action,
		IsActive: isActive,
		IsSystem: isSystem,
		Limit:    limit,
		Offset:   offset,
	}

	result, err := h.permissionService.ListPermissions(c.Request().Context(), req)
	if err != nil {
		return handlerutil.MapError(err)
	}

	return response.Success(c, http.StatusOK, result)
}

func (h Handler) UpdatePermission(c echo.Context) error {
	id, err := handlerutil.PathUUID(c, "id")
	if err != nil {
		return err
	}

	var req param.UpdatePermissionRequest
	if err := handlerutil.Bind(c, &req); err != nil {
		return err
	}

	if req.DisplayName != nil {
		displayName := validator.Trim(*req.DisplayName)
		req.DisplayName = &displayName
	}
	if req.Description != nil {
		description := validator.Trim(*req.Description)
		req.Description = &description
	}

	result, err := h.permissionService.UpdatePermission(c.Request().Context(), id, req)
	if err != nil {
		return handlerutil.MapError(err)
	}

	return response.Success(c, http.StatusOK, result)
}

func (h Handler) DeletePermission(c echo.Context) error {
	id, err := handlerutil.PathUUID(c, "id")
	if err != nil {
		return err
	}

	if err := h.permissionService.DeletePermission(c.Request().Context(), id); err != nil {
		return handlerutil.MapError(err)
	}

	return response.Message(c, http.StatusOK, "deleted successfully")
}
