package audithandler

import (
	"net/http"

	"github.com/khosrotabar/go-rbac-api/internal/param"
	"github.com/khosrotabar/go-rbac-api/internal/server/httpserver/handlerutil"
	"github.com/khosrotabar/go-rbac-api/pkg/response"
	"github.com/khosrotabar/go-rbac-api/pkg/validator"
	"github.com/labstack/echo/v4"
)

func (h Handler) GetAuditLogByID(c echo.Context) error {
	id, err := handlerutil.PathUUID(c, "id")
	if err != nil {
		return err
	}

	result, err := h.auditService.GetAuditLogByID(c.Request().Context(), id)
	if err != nil {
		return handlerutil.MapError(err)
	}

	return response.Success(c, http.StatusOK, result)
}

func (h Handler) ListAuditLogs(c echo.Context) error {
	actorUserID, err := handlerutil.OptionalQueryUUID(c, "actor_user_id")
	if err != nil {
		return err
	}
	targetID, err := handlerutil.OptionalQueryUUID(c, "target_id")
	if err != nil {
		return err
	}
	allowed, err := handlerutil.OptionalQueryBool(c, "allowed")
	if err != nil {
		return err
	}
	createdFrom, err := handlerutil.OptionalQueryTime(c, "created_from")
	if err != nil {
		return err
	}
	createdTo, err := handlerutil.OptionalQueryTime(c, "created_to")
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

	req := param.ListAuditLogsRequest{
		ActorUserID: actorUserID,
		EventType:   validator.Trim(c.QueryParam("event_type")),
		TargetType:  validator.Trim(c.QueryParam("target_type")),
		TargetID:    targetID,
		Service:     service,
		Resource:    resource,
		Action:      action,
		Allowed:     allowed,
		RequestID:   validator.Trim(c.QueryParam("request_id")),
		TraceID:     validator.Trim(c.QueryParam("trace_id")),
		CreatedFrom: createdFrom,
		CreatedTo:   createdTo,
		Limit:       limit,
		Offset:      offset,
	}

	result, err := h.auditService.ListAuditLogs(c.Request().Context(), req)
	if err != nil {
		return handlerutil.MapError(err)
	}

	return response.Success(c, http.StatusOK, result)
}
