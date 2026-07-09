package interceptor

import (
	"context"

	"github.com/khosrotabar/go-rbac-api/internal/auditctx"
	"github.com/khosrotabar/go-rbac-api/internal/param"
	"github.com/khosrotabar/go-rbac-api/internal/service/serviceclientservice"
	"github.com/khosrotabar/go-rbac-api/pkg/logger"
	"go.opentelemetry.io/otel/trace"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/peer"
	"google.golang.org/grpc/status"
)

type serviceClientContextKey struct{}

func ServiceAuth(serviceClientService serviceclientservice.Service) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		serviceName := incomingMetadataValue(ctx, "x-service-name")
		serviceKey := incomingMetadataValue(ctx, "x-service-key")
		if serviceName == "" || serviceKey == "" {
			return nil, status.Error(codes.Unauthenticated, "service authentication required")
		}

		client, err := serviceClientService.Authenticate(ctx, serviceName, serviceKey)
		if err != nil {
			logger.LoggerWithContext(ctx).Warn("gRPC service authentication failed", zap.String("service_name", serviceName))
			return nil, status.Error(codes.Unauthenticated, "invalid service credentials")
		}

		ctx = ContextWithServiceClient(ctx, *client)
		ctx = auditctx.WithActor(ctx, serviceClientAuditActor(ctx, *client))

		return handler(ctx, req)
	}
}

func ContextWithServiceClient(ctx context.Context, client param.AuthenticatedServiceClient) context.Context {
	return context.WithValue(ctx, serviceClientContextKey{}, client)
}

func ServiceClientFromContext(ctx context.Context) (param.AuthenticatedServiceClient, bool) {
	client, ok := ctx.Value(serviceClientContextKey{}).(param.AuthenticatedServiceClient)
	return client, ok
}

func serviceClientAuditActor(ctx context.Context, client param.AuthenticatedServiceClient) auditctx.Actor {
	actor := auditctx.Actor{
		Type:              auditctx.ActorTypeServiceClient,
		ServiceClientID:   &client.ID,
		ServiceClientName: client.Name,
		RequestID:         logger.RequestIDFromContext(ctx),
		UserAgent:         incomingMetadataValue(ctx, "user-agent"),
	}
	if p, ok := peer.FromContext(ctx); ok && p.Addr != nil {
		actor.IPAddress = p.Addr.String()
	}
	spanContext := trace.SpanContextFromContext(ctx)
	if spanContext.IsValid() {
		actor.TraceID = spanContext.TraceID().String()
		actor.SpanID = spanContext.SpanID().String()
	}

	return actor
}
