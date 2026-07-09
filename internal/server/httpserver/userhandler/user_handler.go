package userhandler

import (
	"net/http"

	"github.com/khosrotabar/go-rbac-api/internal/param"
	"github.com/khosrotabar/go-rbac-api/internal/server/httpserver/handlerutil"
	"github.com/khosrotabar/go-rbac-api/pkg/response"
	"github.com/khosrotabar/go-rbac-api/pkg/validator"
	"github.com/labstack/echo/v4"
)

func (h Handler) CreateUser(c echo.Context) error {
	var req param.CreateUserRequest
	if err := handlerutil.Bind(c, &req); err != nil {
		return err
	}

	req.Email = validator.Trim(req.Email)
	req.Username = validator.Trim(req.Username)
	req.Password = validator.Trim(req.Password)
	req.IdentityProvider = validator.NormalizeKey(req.IdentityProvider)
	if req.IdentityProvider == "" {
		req.IdentityProvider = "local"
	}
	req.ExternalSubject = validator.Trim(req.ExternalSubject)
	req.FirstName = validator.Trim(req.FirstName)
	req.LastName = validator.Trim(req.LastName)

	if err := validator.RequiredString(req.Email, "email"); err != nil {
		return handlerutil.ValidationError(err)
	}
	if err := validator.Email(req.Email); err != nil {
		return handlerutil.ValidationError(err)
	}
	if err := validator.Slug(req.IdentityProvider, "identity_provider"); err != nil {
		return handlerutil.ValidationError(err)
	}
	if req.IdentityProvider == "local" && req.Password == "" {
		return handlerutil.ValidationError(validator.RequiredString(req.Password, "password"))
	}
	if req.Password != "" {
		if err := validator.Password(req.Password); err != nil {
			return handlerutil.ValidationError(err)
		}
	}

	result, err := h.userService.CreateUser(c.Request().Context(), req)
	if err != nil {
		return handlerutil.MapError(err)
	}

	return response.Success(c, http.StatusCreated, result)
}

func (h Handler) GetUserByID(c echo.Context) error {
	id, err := handlerutil.PathUUID(c, "id")
	if err != nil {
		return err
	}

	result, err := h.userService.GetUserByID(c.Request().Context(), id)
	if err != nil {
		return handlerutil.MapError(err)
	}

	return response.Success(c, http.StatusOK, result)
}

func (h Handler) ListUsers(c echo.Context) error {
	isActive, err := handlerutil.OptionalQueryBool(c, "is_active")
	if err != nil {
		return err
	}

	limit, offset, err := handlerutil.QueryPagination(c)
	if err != nil {
		return err
	}

	req := param.ListUsersRequest{
		Search:   validator.Trim(c.QueryParam("search")),
		Email:    validator.Trim(c.QueryParam("email")),
		Username: validator.Trim(c.QueryParam("username")),
		IsActive: isActive,
		Limit:    limit,
		Offset:   offset,
	}
	if err := validator.OptionalEmail(req.Email); err != nil {
		return handlerutil.ValidationError(err)
	}

	result, err := h.userService.ListUsers(c.Request().Context(), req)
	if err != nil {
		return handlerutil.MapError(err)
	}

	return response.Success(c, http.StatusOK, result)
}

func (h Handler) UpdateUser(c echo.Context) error {
	id, err := handlerutil.PathUUID(c, "id")
	if err != nil {
		return err
	}

	var req param.UpdateUserRequest
	if err := handlerutil.Bind(c, &req); err != nil {
		return err
	}

	if req.Email != nil {
		email := validator.Trim(*req.Email)
		req.Email = &email
		if err := validator.Email(email); err != nil {
			return handlerutil.ValidationError(err)
		}
	}
	if req.Username != nil {
		username := validator.Trim(*req.Username)
		req.Username = &username
	}
	if req.IdentityProvider != nil {
		identityProvider := validator.NormalizeKey(*req.IdentityProvider)
		if identityProvider == "" {
			identityProvider = "local"
		}
		if err := validator.Slug(identityProvider, "identity_provider"); err != nil {
			return handlerutil.ValidationError(err)
		}
		req.IdentityProvider = &identityProvider
	}
	if req.ExternalSubject != nil {
		externalSubject := validator.Trim(*req.ExternalSubject)
		req.ExternalSubject = &externalSubject
	}
	if req.FirstName != nil {
		firstName := validator.Trim(*req.FirstName)
		req.FirstName = &firstName
	}
	if req.LastName != nil {
		lastName := validator.Trim(*req.LastName)
		req.LastName = &lastName
	}

	result, err := h.userService.UpdateUser(c.Request().Context(), id, req)
	if err != nil {
		return handlerutil.MapError(err)
	}

	return response.Success(c, http.StatusOK, result)
}

func (h Handler) DeleteUser(c echo.Context) error {
	id, err := handlerutil.PathUUID(c, "id")
	if err != nil {
		return err
	}

	if err := h.userService.DeleteUser(c.Request().Context(), id); err != nil {
		return handlerutil.MapError(err)
	}

	return response.Message(c, http.StatusOK, "deleted successfully")
}
