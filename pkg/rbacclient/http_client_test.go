package rbacclient

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestHTTPAuthorizeParsesAllowedTrue(t *testing.T) {
	client := newTestHTTPClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assertServiceHeaders(t, r)
		if r.URL.Path != "/api/v1/authorize" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"success": true,
			"data": map[string]any{
				"allowed":    true,
				"reason":     "permission granted through role",
				"permission": "billing.invoices.approve",
			},
		})
	}))
	defer client.Close()

	resp, err := client.Authorize(context.Background(), AuthorizeRequest{
		IdentityProvider: "local",
		Subject:          "demo-finance-sub",
		Service:          "billing",
		Resource:         "invoices",
		Action:           "approve",
	})
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if !resp.Allowed {
		t.Fatal("expected allowed=true")
	}
	if resp.Permission != "billing.invoices.approve" {
		t.Fatalf("unexpected permission: %s", resp.Permission)
	}
}

func TestHTTPAuthorizeParsesAllowedFalseWithoutError(t *testing.T) {
	client := newTestHTTPClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assertServiceHeaders(t, r)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"success": true,
			"data": map[string]any{
				"allowed":    false,
				"reason":     "missing permission",
				"permission": "billing.invoices.delete",
			},
		})
	}))
	defer client.Close()

	resp, err := client.Authorize(context.Background(), AuthorizeRequest{
		IdentityProvider: "local",
		Subject:          "demo-finance-sub",
		Service:          "billing",
		Resource:         "invoices",
		Action:           "delete",
	})
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if !IsPermissionDenied(resp) {
		t.Fatal("expected denied authorization response")
	}
}

func TestHTTPErrorResponseReturnsSDKError(t *testing.T) {
	client := newTestHTTPClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assertServiceHeaders(t, r)
		w.WriteHeader(http.StatusUnauthorized)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"success": false,
			"error": map[string]any{
				"code":    "SERVICE_AUTH_INVALID",
				"message": "invalid service credentials",
			},
		})
	}))
	defer client.Close()

	_, err := client.Authorize(context.Background(), AuthorizeRequest{
		IdentityProvider: "local",
		Subject:          "demo-finance-sub",
		Service:          "billing",
		Resource:         "invoices",
		Action:           "approve",
	})
	if err == nil {
		t.Fatal("expected error")
	}
	sdkErr, ok := err.(*Error)
	if !ok {
		t.Fatalf("expected SDK error, got %T", err)
	}
	if sdkErr.Code != "SERVICE_AUTH_INVALID" {
		t.Fatalf("unexpected code: %s", sdkErr.Code)
	}
	if sdkErr.StatusCode != http.StatusUnauthorized {
		t.Fatalf("unexpected status code: %d", sdkErr.StatusCode)
	}
}

func TestHTTPSyncIdentityParsesCreated(t *testing.T) {
	tests := []struct {
		name    string
		created bool
	}{
		{name: "created true", created: true},
		{name: "created false", created: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client := newTestHTTPClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				assertServiceHeaders(t, r)
				if r.URL.Path != "/api/v1/identities/sync" {
					t.Fatalf("unexpected path: %s", r.URL.Path)
				}

				_ = json.NewEncoder(w).Encode(map[string]any{
					"success": true,
					"data": map[string]any{
						"created": tt.created,
						"user": map[string]any{
							"id":                "user-1",
							"email":             "finance@example.com",
							"username":          "finance",
							"first_name":        "Finance",
							"last_name":         "Manager",
							"identity_provider": "local",
							"external_subject":  "demo-finance-sub",
							"is_active":         true,
							"is_verified":       true,
						},
					},
				})
			}))
			defer client.Close()

			resp, err := client.SyncIdentity(context.Background(), SyncIdentityRequest{
				IdentityProvider: "local",
				Subject:          "demo-finance-sub",
				Email:            "finance@example.com",
				Username:         "finance",
			})
			if err != nil {
				t.Fatalf("expected nil error, got %v", err)
			}
			if resp.Created != tt.created {
				t.Fatalf("expected created=%v, got %v", tt.created, resp.Created)
			}
			if resp.User.ID != "user-1" || resp.User.ExternalSubject != "demo-finance-sub" {
				t.Fatalf("unexpected user: %+v", resp.User)
			}
		})
	}
}

func newTestHTTPClient(t *testing.T, handler http.Handler) Client {
	t.Helper()

	return &httpClient{
		baseURL:     "http://rbac.test",
		serviceName: "billing-service",
		serviceKey:  "rbac_sk_test",
		timeout:     5 * time.Second,
		client: &http.Client{
			Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
				recorder := httptest.NewRecorder()
				handler.ServeHTTP(recorder, req)
				result := recorder.Result()
				return &http.Response{
					StatusCode: result.StatusCode,
					Header:     result.Header,
					Body:       io.NopCloser(strings.NewReader(recorder.Body.String())),
					Request:    req,
				}, nil
			}),
		},
	}
}

func assertServiceHeaders(t *testing.T, r *http.Request) {
	t.Helper()

	if got := r.Header.Get("X-Service-Name"); got != "billing-service" {
		t.Fatalf("unexpected service name header: %s", got)
	}
	if got := r.Header.Get("X-Service-Key"); got != "rbac_sk_test" {
		t.Fatalf("unexpected service key header: %s", got)
	}
	if got := r.Header.Get("Content-Type"); got != "application/json" {
		t.Fatalf("unexpected content type: %s", got)
	}
}

type roundTripFunc func(req *http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}
