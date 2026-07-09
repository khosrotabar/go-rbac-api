package auditctx

import (
	"context"

	"github.com/google/uuid"
)

type ActorType string

const (
	ActorTypeAdminUser     ActorType = "admin_user"
	ActorTypeServiceClient ActorType = "service_client"
)

type Actor struct {
	Type              ActorType
	UserID            *uuid.UUID
	Email             string
	Username          string
	ServiceClientID   *uuid.UUID
	ServiceClientName string
	RequestID         string
	TraceID           string
	SpanID            string
	IPAddress         string
	UserAgent         string
}

type actorContextKey struct{}

func WithActor(ctx context.Context, actor Actor) context.Context {
	return context.WithValue(ctx, actorContextKey{}, actor)
}

func ActorFromContext(ctx context.Context) (Actor, bool) {
	actor, ok := ctx.Value(actorContextKey{}).(Actor)
	return actor, ok
}
