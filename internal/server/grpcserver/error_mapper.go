package grpcserver

import (
	"context"
	"errors"

	"github.com/khosrotabar/go-rbac-api/internal/service/serviceerror"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func ErrorMapper() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		resp, err := handler(ctx, req)
		if err != nil {
			return nil, MapError(err)
		}

		return resp, nil
	}
}

func MapError(err error) error {
	if err == nil {
		return nil
	}
	if _, ok := status.FromError(err); ok {
		return err
	}

	var svcErr serviceerror.Error
	if !errors.As(err, &svcErr) {
		return status.Error(codes.Internal, "internal server error")
	}

	switch svcErr.Code {
	case serviceerror.ErrValidation:
		return status.Error(codes.InvalidArgument, svcErr.Message)
	case serviceerror.ErrNotFound:
		return status.Error(codes.NotFound, svcErr.Message)
	case serviceerror.ErrConflict:
		return status.Error(codes.AlreadyExists, svcErr.Message)
	case serviceerror.ErrForbidden, serviceerror.ErrSystemProtected:
		return status.Error(codes.PermissionDenied, svcErr.Message)
	case serviceerror.ErrAuthInvalid, serviceerror.ErrAccessExpired, serviceerror.ErrSessionExpired, serviceerror.ErrRefreshExpired:
		return status.Error(codes.Unauthenticated, svcErr.Message)
	default:
		return status.Error(codes.Internal, "internal server error")
	}
}
