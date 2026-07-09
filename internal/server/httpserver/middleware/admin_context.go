package middleware

import (
	"context"

	"github.com/khosrotabar/go-rbac-api/internal/param"
)

type adminSessionContextKey struct{}

func SetAdminSession(ctx context.Context, session param.AuthenticatedAdminSession) context.Context {
	return context.WithValue(ctx, adminSessionContextKey{}, session)
}

func GetAdminSession(ctx context.Context) (param.AuthenticatedAdminSession, bool) {
	session, ok := ctx.Value(adminSessionContextKey{}).(param.AuthenticatedAdminSession)
	return session, ok
}
