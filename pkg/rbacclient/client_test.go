package rbacclient

import (
	"encoding/json"
	"errors"
	"net/http"
	"testing"
)

func TestNewConfigValidation(t *testing.T) {
	tests := []struct {
		name    string
		cfg     Config
		message string
	}{
		{
			name: "missing service name",
			cfg: Config{
				Transport:  TransportHTTP,
				BaseURL:    "http://localhost:8080",
				ServiceKey: "service-key",
			},
			message: "service name is required",
		},
		{
			name: "missing service key",
			cfg: Config{
				Transport:   TransportHTTP,
				BaseURL:     "http://localhost:8080",
				ServiceName: "billing-service",
			},
			message: "service key is required",
		},
		{
			name: "missing HTTP base URL",
			cfg: Config{
				Transport:   TransportHTTP,
				ServiceName: "billing-service",
				ServiceKey:  "service-key",
			},
			message: "base URL is required for HTTP transport",
		},
		{
			name: "missing gRPC address",
			cfg: Config{
				Transport:   TransportGRPC,
				ServiceName: "billing-service",
				ServiceKey:  "service-key",
			},
			message: "gRPC address is required for gRPC transport",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := New(tt.cfg)
			if err == nil {
				t.Fatal("expected error")
			}

			assertConfigError(t, err, tt.message)
		})
	}
}

func assertConfigError(t *testing.T, err error, message string) {
	t.Helper()

	var sdkErr *Error
	if !errors.As(err, &sdkErr) {
		t.Fatalf("expected SDK error, got %T", err)
	}
	if sdkErr.Code != CodeInvalidConfig {
		t.Fatalf("expected %s, got %s", CodeInvalidConfig, sdkErr.Code)
	}
	if sdkErr.Message != message {
		t.Fatalf("expected message %q, got %q", message, sdkErr.Message)
	}
}

func TestHTTPClientIntrospectSessionUsesUserSessionHeader(t *testing.T) {
	client := newTestHTTPClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assertServiceHeaders(t, r)
		if r.URL.Path != "/api/v1/auth/introspect" {
			t.Fatalf("unexpected path %s", r.URL.Path)
		}
		if got := r.Header.Get("X-User-Session"); got != "rbac_sess_test" {
			t.Fatalf("expected user session header, got %q", got)
		}
		if got := r.Header.Get("Authorization"); got != "" {
			t.Fatalf("expected no authorization header, got %q", got)
		}

		if err := json.NewEncoder(w).Encode(map[string]any{
			"success": true,
			"data": map[string]any{
				"user_id":           "user-1",
				"email":             "finance@example.com",
				"username":          "finance",
				"identity_provider": "local",
				"subject":           "demo-finance-sub",
				"is_active":         true,
				"is_verified":       true,
			},
		}); err != nil {
			t.Fatalf("encode response: %v", err)
		}
	}))
	defer client.Close()

	result, err := client.IntrospectSession(t.Context(), " rbac_sess_test ")
	if err != nil {
		t.Fatalf("introspect session: %v", err)
	}
	if result.UserID != "user-1" || result.Subject != "demo-finance-sub" {
		t.Fatalf("unexpected response: %+v", result)
	}
}
