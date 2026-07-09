package middleware

import (
	"encoding/json"
	"net/http"

	"github.com/khosrotabar/go-rbac-api/pkg/rbacclient"
)

const (
	billingService  = "billing"
	invoiceResource = "invoices"
)

func RequirePermission(client rbacclient.Client, action string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		identity, ok := IdentityFromContext(r.Context())
		if !ok {
			writeError(w, http.StatusUnauthorized, "AUTH_REQUIRED", "authentication required", "")
			return
		}

		req := rbacclient.AuthorizeRequest{
			Service:  billingService,
			Resource: invoiceResource,
			Action:   action,
		}
		if identity.UserID != "" {
			req.UserID = identity.UserID
		} else if identity.IdentityProvider != "" && identity.Subject != "" {
			req.IdentityProvider = identity.IdentityProvider
			req.Subject = identity.Subject
		} else {
			writeError(w, http.StatusUnauthorized, "AUTH_REQUIRED", "authentication required", "")
			return
		}

		result, err := client.Authorize(r.Context(), req)
		if err != nil {
			writeError(w, http.StatusServiceUnavailable, "RBAC_UNAVAILABLE", "authorization service unavailable", "")
			return
		}
		if result == nil {
			writeError(w, http.StatusServiceUnavailable, "RBAC_UNAVAILABLE", "authorization service unavailable", "")
			return
		}
		if !result.Allowed {
			writeError(w, http.StatusForbidden, "PERMISSION_DENIED", "permission denied", result.Reason)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func writeError(w http.ResponseWriter, status int, code string, message string, reason string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	payload := map[string]any{
		"success": false,
		"error": map[string]any{
			"code":    code,
			"message": message,
		},
	}
	if reason != "" {
		payload["error"].(map[string]any)["reason"] = reason
	}

	_ = json.NewEncoder(w).Encode(payload)
}
