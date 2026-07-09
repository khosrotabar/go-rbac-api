package middleware

import (
	"context"

	"github.com/khosrotabar/go-rbac-api/internal/param"
)

type serviceClientContextKey struct{}

func SetServiceClient(ctx context.Context, client param.AuthenticatedServiceClient) context.Context {
	return context.WithValue(ctx, serviceClientContextKey{}, client)
}

func GetServiceClient(ctx context.Context) (param.AuthenticatedServiceClient, bool) {
	client, ok := ctx.Value(serviceClientContextKey{}).(param.AuthenticatedServiceClient)
	return client, ok
}
