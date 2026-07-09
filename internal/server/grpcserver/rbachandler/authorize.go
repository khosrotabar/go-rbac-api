package rbachandler

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/google/uuid"
	rbacv1 "github.com/khosrotabar/go-rbac-api/api/gen/go/rbac/v1"
	"github.com/khosrotabar/go-rbac-api/internal/param"
	"github.com/khosrotabar/go-rbac-api/pkg/validator"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gorm.io/datatypes"
)

func (h Handler) Authorize(ctx context.Context, req *rbacv1.AuthorizeRequest) (*rbacv1.AuthorizeResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "request is required")
	}

	var userID *uuid.UUID
	if validator.Trim(req.GetUserId()) != "" {
		parsedUserID, err := uuid.Parse(validator.Trim(req.GetUserId()))
		if err != nil {
			return nil, status.Error(codes.InvalidArgument, "user_id is invalid")
		}
		userID = &parsedUserID
	}

	identityProvider := validator.NormalizeKey(req.GetIdentityProvider())
	subject := validator.Trim(req.GetSubject())
	if userID == nil {
		if subject == "" {
			return nil, status.Error(codes.InvalidArgument, "user_id or subject is required")
		}
		if identityProvider == "" {
			identityProvider = "local"
		}
		if err := validator.Slug(identityProvider, "identity_provider"); err != nil {
			return nil, status.Error(codes.InvalidArgument, err.Error())
		}
	}

	service := validator.NormalizeKey(req.GetService())
	resource := validator.NormalizeKey(req.GetResource())
	action := validator.NormalizeKey(req.GetAction())
	if err := validator.RequiredString(service, "service"); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	if err := validator.RequiredString(resource, "resource"); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	if err := validator.RequiredString(action, "action"); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	if err := validator.Slug(service, "service"); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	if err := validator.Slug(resource, "resource"); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	if err := validator.Slug(action, "action"); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	traceID, spanID := traceIDsFromContext(ctx)
	result, err := h.authorizationService.Authorize(ctx, param.AuthorizeRequest{
		UserID:           userID,
		IdentityProvider: identityProvider,
		Subject:          subject,
		Service:          service,
		Resource:         resource,
		Action:           action,
		RequestID:        requestIDFromContext(ctx),
		TraceID:          traceID,
		SpanID:           spanID,
		IPAddress:        ipAddressFromContext(ctx),
		UserAgent:        userAgentFromContext(ctx),
		Metadata:         metadataJSON(req.GetMetadata()),
	})
	if err != nil {
		return nil, err
	}

	return toAuthorizeResponse(result), nil
}

func toAuthorizeResponse(result *param.AuthorizeResponse) *rbacv1.AuthorizeResponse {
	response := &rbacv1.AuthorizeResponse{
		Allowed:    result.Allowed,
		Reason:     result.Reason,
		Permission: strings.TrimSpace(result.Permission),
	}
	if result.MatchedRoleID != nil {
		response.MatchedRoleId = result.MatchedRoleID.String()
	}
	if result.MatchedPermissionID != nil {
		response.MatchedPermissionId = result.MatchedPermissionID.String()
	}

	return response
}

func metadataJSON(metadata map[string]string) datatypes.JSON {
	if len(metadata) == 0 {
		return datatypes.JSON([]byte("{}"))
	}
	value, err := json.Marshal(metadata)
	if err != nil {
		return datatypes.JSON([]byte("{}"))
	}

	return datatypes.JSON(value)
}
