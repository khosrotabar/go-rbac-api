package authorizationhandler

import (
	"net/http"

	"github.com/google/uuid"
	"github.com/khosrotabar/go-rbac-api/internal/param"
	"github.com/khosrotabar/go-rbac-api/internal/server/httpserver/handlerutil"
	"github.com/khosrotabar/go-rbac-api/pkg/response"
	"github.com/khosrotabar/go-rbac-api/pkg/validator"
	"github.com/labstack/echo/v4"
	"gorm.io/datatypes"
)

type authorizeHTTPRequest struct {
	UserID           string         `json:"user_id"`
	IdentityProvider string         `json:"identity_provider"`
	Subject          string         `json:"subject"`
	Service          string         `json:"service"`
	Resource         string         `json:"resource"`
	Action           string         `json:"action"`
	Metadata         datatypes.JSON `json:"metadata"`
}

func (h Handler) Authorize(c echo.Context) error {
	var httpReq authorizeHTTPRequest
	if err := handlerutil.Bind(c, &httpReq); err != nil {
		return err
	}

	req := param.AuthorizeRequest{
		IdentityProvider: validator.NormalizeKey(httpReq.IdentityProvider),
		Subject:          validator.Trim(httpReq.Subject),
		Service:          validator.NormalizeKey(httpReq.Service),
		Resource:         validator.NormalizeKey(httpReq.Resource),
		Action:           validator.NormalizeKey(httpReq.Action),
		Metadata:         httpReq.Metadata,
	}

	userID := validator.Trim(httpReq.UserID)
	if userID != "" {
		parsedUserID, err := validator.ParseUUID(userID, "user_id")
		if err != nil {
			return handlerutil.ValidationError(err)
		}
		req.UserID = &parsedUserID
	} else {
		if req.IdentityProvider == "" {
			req.IdentityProvider = "local"
		}
		if err := validator.Slug(req.IdentityProvider, "identity_provider"); err != nil {
			return handlerutil.ValidationError(err)
		}
		if err := validator.RequiredString(req.Subject, "subject"); err != nil {
			return handlerutil.ValidationError(err)
		}
	}

	if req.UserID != nil && *req.UserID == uuid.Nil {
		return handlerutil.ValidationError(validator.RequiredUUID(*req.UserID, "user_id"))
	}

	if err := validator.Slug(req.Service, "service"); err != nil {
		return handlerutil.ValidationError(err)
	}
	if err := validator.Slug(req.Resource, "resource"); err != nil {
		return handlerutil.ValidationError(err)
	}
	if err := validator.Slug(req.Action, "action"); err != nil {
		return handlerutil.ValidationError(err)
	}

	traceID, spanID := handlerutil.TraceIDs(c)
	req.RequestID = handlerutil.RequestID(c)
	req.TraceID = traceID
	req.SpanID = spanID
	req.IPAddress = c.RealIP()
	req.UserAgent = c.Request().UserAgent()

	result, err := h.authorizationService.Authorize(c.Request().Context(), req)
	if err != nil {
		return handlerutil.MapError(err)
	}

	return response.Success(c, http.StatusOK, result)
}
