package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/khosrotabar/go-rbac-api/pkg/rbacclient"
)

type Identity struct {
	UserID           string
	Email            string
	Username         string
	IdentityProvider string
	Subject          string
}

type identityContextKey struct{}

func FakeAuth(client rbacclient.Client, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		session := strings.TrimSpace(r.Header.Get("Authorization"))
		if session != "" {
			identity, err := introspectSession(r, client, session)
			if err != nil {
				status := http.StatusServiceUnavailable
				code := "RBAC_UNAVAILABLE"
				message := "authorization service unavailable"
				if rbacclient.IsUnauthorized(err) {
					status = http.StatusUnauthorized
					code = "AUTH_SESSION_EXPIRED"
					message = "session expired or invalid"
				}

				writeError(w, status, code, message, "")
				return
			}

			ctx := context.WithValue(r.Context(), identityContextKey{}, identity)
			next.ServeHTTP(w, r.WithContext(ctx))
			return
		}

		identityProvider := strings.TrimSpace(r.Header.Get("X-Identity-Provider"))
		subject := strings.TrimSpace(r.Header.Get("X-User-Subject"))
		if identityProvider == "" || subject == "" {
			writeError(w, http.StatusUnauthorized, "AUTH_REQUIRED", "authentication required", "")
			return
		}

		ctx := context.WithValue(r.Context(), identityContextKey{}, Identity{
			IdentityProvider: identityProvider,
			Subject:          subject,
		})
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func introspectSession(r *http.Request, client rbacclient.Client, session string) (Identity, error) {
	result, err := client.IntrospectSession(r.Context(), session)
	if err != nil {
		return Identity{}, err
	}

	return Identity{
		UserID:           result.UserID,
		Email:            result.Email,
		Username:         result.Username,
		IdentityProvider: result.IdentityProvider,
		Subject:          result.Subject,
	}, nil
}

func IdentityFromContext(ctx context.Context) (Identity, bool) {
	identity, ok := ctx.Value(identityContextKey{}).(Identity)
	return identity, ok
}
