package rbachandler

import (
	"context"

	rbacv1 "github.com/khosrotabar/go-rbac-api/api/gen/go/rbac/v1"
	"github.com/khosrotabar/go-rbac-api/internal/param"
	"github.com/khosrotabar/go-rbac-api/pkg/validator"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (h Handler) IntrospectSession(ctx context.Context, req *rbacv1.IntrospectSessionRequest) (*rbacv1.IntrospectSessionResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "request is required")
	}

	session := validator.Trim(req.GetSession())
	if session == "" {
		return nil, status.Error(codes.InvalidArgument, "session is required")
	}

	result, err := h.authService.IntrospectSession(ctx, param.IntrospectSessionRequest{Session: session})
	if err != nil {
		return nil, err
	}

	return &rbacv1.IntrospectSessionResponse{
		UserId:           result.UserID,
		Email:            result.Email,
		Username:         result.Username,
		IdentityProvider: result.IdentityProvider,
		Subject:          result.Subject,
		IsActive:         result.IsActive,
		IsVerified:       result.IsVerified,
	}, nil
}
