package rolehandler

import (
	"net/http"

	"github.com/khosrotabar/go-rbac-api/internal/param"
	"github.com/khosrotabar/go-rbac-api/internal/server/httpserver/handlerutil"
	"github.com/khosrotabar/go-rbac-api/pkg/response"
	"github.com/khosrotabar/go-rbac-api/pkg/validator"
	"github.com/labstack/echo/v4"
)

func (h Handler) CreateRole(c echo.Context) error {
	var req param.CreateRoleRequest
	if err := handlerutil.Bind(c, &req); err != nil {
		return err
	}

	req.Service = validator.NormalizeKey(req.Service)
	if req.Service == "" {
		req.Service = "global"
	}
	req.Name = validator.NormalizeKey(req.Name)
	req.DisplayName = validator.Trim(req.DisplayName)
	req.Description = validator.Trim(req.Description)

	if err := validator.Slug(req.Service, "service"); err != nil {
		return handlerutil.ValidationError(err)
	}
	if err := validator.Slug(req.Name, "name"); err != nil {
		return handlerutil.ValidationError(err)
	}

	result, err := h.roleService.CreateRole(c.Request().Context(), req)
	if err != nil {
		return handlerutil.MapError(err)
	}

	return response.Success(c, http.StatusCreated, result)
}

func (h Handler) GetRoleByID(c echo.Context) error {
	id, err := handlerutil.PathUUID(c, "id")
	if err != nil {
		return err
	}

	result, err := h.roleService.GetRoleByID(c.Request().Context(), id)
	if err != nil {
		return handlerutil.MapError(err)
	}

	return response.Success(c, http.StatusOK, result)
}

func (h Handler) GetRoleByName(c echo.Context) error {
	service := validator.NormalizeKey(c.QueryParam("service"))
	if service == "" {
		service = "global"
	}
	name := validator.NormalizeKey(c.QueryParam("name"))

	if err := validator.Slug(service, "service"); err != nil {
		return handlerutil.ValidationError(err)
	}
	if err := validator.Slug(name, "name"); err != nil {
		return handlerutil.ValidationError(err)
	}

	result, err := h.roleService.GetRoleByName(c.Request().Context(), service, name)
	if err != nil {
		return handlerutil.MapError(err)
	}

	return response.Success(c, http.StatusOK, result)
}

func (h Handler) ListRoles(c echo.Context) error {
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
	if err := validator.OptionalSlug(service, "service"); err != nil {
		return handlerutil.ValidationError(err)
	}

	req := param.ListRolesRequest{
		Search:   validator.Trim(c.QueryParam("search")),
		Service:  service,
		IsActive: isActive,
		IsSystem: isSystem,
		Limit:    limit,
		Offset:   offset,
	}

	result, err := h.roleService.ListRoles(c.Request().Context(), req)
	if err != nil {
		return handlerutil.MapError(err)
	}

	return response.Success(c, http.StatusOK, result)
}

func (h Handler) UpdateRole(c echo.Context) error {
	id, err := handlerutil.PathUUID(c, "id")
	if err != nil {
		return err
	}

	var req param.UpdateRoleRequest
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

	result, err := h.roleService.UpdateRole(c.Request().Context(), id, req)
	if err != nil {
		return handlerutil.MapError(err)
	}

	return response.Success(c, http.StatusOK, result)
}

func (h Handler) DeleteRole(c echo.Context) error {
	id, err := handlerutil.PathUUID(c, "id")
	if err != nil {
		return err
	}

	if err := h.roleService.DeleteRole(c.Request().Context(), id); err != nil {
		return handlerutil.MapError(err)
	}

	return response.Message(c, http.StatusOK, "deleted successfully")
}
