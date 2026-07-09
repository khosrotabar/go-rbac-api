package serviceclienthandler

import (
	"net/http"

	"github.com/khosrotabar/go-rbac-api/internal/param"
	"github.com/khosrotabar/go-rbac-api/internal/server/httpserver/handlerutil"
	"github.com/khosrotabar/go-rbac-api/pkg/response"
	"github.com/khosrotabar/go-rbac-api/pkg/validator"
	"github.com/labstack/echo/v4"
)

func (h Handler) CreateServiceClient(c echo.Context) error {
	var req param.CreateServiceClientRequest
	if err := handlerutil.Bind(c, &req); err != nil {
		return err
	}

	req.Name = validator.NormalizeKey(req.Name)
	req.DisplayName = validator.Trim(req.DisplayName)
	req.Description = validator.Trim(req.Description)

	if err := validator.RequiredString(req.Name, "name"); err != nil {
		return handlerutil.ValidationError(err)
	}
	if err := validator.Slug(req.Name, "name"); err != nil {
		return handlerutil.ValidationError(err)
	}

	result, err := h.serviceClientService.CreateServiceClient(c.Request().Context(), req)
	if err != nil {
		return handlerutil.MapError(err)
	}

	return response.Success(c, http.StatusCreated, result)
}

func (h Handler) GetServiceClientByID(c echo.Context) error {
	id, err := handlerutil.PathUUID(c, "id")
	if err != nil {
		return err
	}

	result, err := h.serviceClientService.GetServiceClientByID(c.Request().Context(), id)
	if err != nil {
		return handlerutil.MapError(err)
	}

	return response.Success(c, http.StatusOK, result)
}

func (h Handler) ListServiceClients(c echo.Context) error {
	isActive, err := handlerutil.OptionalQueryBool(c, "is_active")
	if err != nil {
		return err
	}

	limit, offset, err := handlerutil.QueryPagination(c)
	if err != nil {
		return err
	}

	req := param.ListServiceClientsRequest{
		Search:   validator.Trim(c.QueryParam("search")),
		IsActive: isActive,
		Limit:    limit,
		Offset:   offset,
	}

	result, err := h.serviceClientService.ListServiceClients(c.Request().Context(), req)
	if err != nil {
		return handlerutil.MapError(err)
	}

	return response.Success(c, http.StatusOK, result)
}

func (h Handler) DeleteServiceClient(c echo.Context) error {
	id, err := handlerutil.PathUUID(c, "id")
	if err != nil {
		return err
	}

	if err := h.serviceClientService.DeleteServiceClient(c.Request().Context(), id); err != nil {
		return handlerutil.MapError(err)
	}

	return response.Message(c, http.StatusOK, "deleted successfully")
}
