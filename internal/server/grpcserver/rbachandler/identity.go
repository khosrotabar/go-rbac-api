package rbachandler

import (
	"context"

	rbacv1 "github.com/khosrotabar/go-rbac-api/api/gen/go/rbac/v1"
	"github.com/khosrotabar/go-rbac-api/internal/param"
	"github.com/khosrotabar/go-rbac-api/pkg/validator"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (h Handler) SyncIdentity(ctx context.Context, req *rbacv1.SyncIdentityRequest) (*rbacv1.SyncIdentityResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "request is required")
	}

	identityProvider := validator.NormalizeKey(req.GetIdentityProvider())
	subject := validator.Trim(req.GetSubject())
	email := validator.NormalizeKey(req.GetEmail())
	username := validator.Trim(req.GetUsername())
	firstName := validator.Trim(req.GetFirstName())
	lastName := validator.Trim(req.GetLastName())

	if err := validator.RequiredString(identityProvider, "identity_provider"); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	if err := validator.Slug(identityProvider, "identity_provider"); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	if err := validator.RequiredString(subject, "subject"); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	if err := validator.RequiredString(email, "email"); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	if err := validator.Email(email); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	result, err := h.identityService.SyncIdentity(ctx, param.SyncIdentityRequest{
		IdentityProvider: identityProvider,
		Subject:          subject,
		Email:            email,
		Username:         username,
		FirstName:        firstName,
		LastName:         lastName,
		IsVerified:       req.IsVerified,
	})
	if err != nil {
		return nil, err
	}

	return toSyncIdentityResponse(result), nil
}

func toSyncIdentityResponse(result *param.SyncIdentityResponse) *rbacv1.SyncIdentityResponse {
	return &rbacv1.SyncIdentityResponse{
		Created: result.Created,
		User: &rbacv1.User{
			Id:               result.User.ID.String(),
			Email:            result.User.Email,
			Username:         result.User.Username,
			FirstName:        result.User.FirstName,
			LastName:         result.User.LastName,
			IdentityProvider: result.User.IdentityProvider,
			ExternalSubject:  result.User.ExternalSubject,
			IsActive:         result.User.IsActive,
			IsVerified:       result.User.IsVerified,
		},
	}
}
