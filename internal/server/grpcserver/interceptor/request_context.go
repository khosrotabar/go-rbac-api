package interceptor

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"github.com/khosrotabar/go-rbac-api/pkg/logger"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

func RequestContext() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		requestID := incomingMetadataValue(ctx, "x-request-id")
		if requestID == "" {
			requestID = uuid.NewString()
		}

		ctx = logger.ContextWithRequestID(ctx, requestID)
		return handler(ctx, req)
	}
}

func incomingMetadataValue(ctx context.Context, key string) string {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return ""
	}
	values := md.Get(strings.ToLower(key))
	if len(values) == 0 {
		return ""
	}

	return strings.TrimSpace(values[0])
}
