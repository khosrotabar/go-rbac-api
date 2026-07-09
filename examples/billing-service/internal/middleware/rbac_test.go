package middleware

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/khosrotabar/go-rbac-api/pkg/rbacclient"
)

func TestRequirePermissionFailsWithoutIdentity(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/api/v1/invoices", nil)
	rec := httptest.NewRecorder()

	RequirePermission(fakeAuthorizeClient{}, "read", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Fatal("handler should not be called")
	})).ServeHTTP(rec, req)

	assertErrorResponse(t, rec, http.StatusUnauthorized, "AUTH_REQUIRED")
}

func TestRequirePermissionFailsWhenDenied(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/api/v1/invoices", nil)
	req = req.WithContext(context.WithValue(req.Context(), identityContextKey{}, Identity{
		IdentityProvider: "local",
		Subject:          "demo-viewer-sub",
	}))
	rec := httptest.NewRecorder()

	RequirePermission(fakeAuthorizeClient{resp: &rbacclient.AuthorizeResponse{Allowed: false, Reason: "missing permission"}}, "approve", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Fatal("handler should not be called")
	})).ServeHTTP(rec, req)

	assertErrorResponse(t, rec, http.StatusForbidden, "PERMISSION_DENIED")
}

func TestRequirePermissionFailsOnNilResponse(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/api/v1/invoices", nil)
	req = req.WithContext(context.WithValue(req.Context(), identityContextKey{}, Identity{
		UserID: "user-id",
	}))
	rec := httptest.NewRecorder()

	RequirePermission(fakeAuthorizeClient{}, "read", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Fatal("handler should not be called")
	})).ServeHTTP(rec, req)

	assertErrorResponse(t, rec, http.StatusServiceUnavailable, "RBAC_UNAVAILABLE")
}

func assertErrorResponse(t *testing.T, rec *httptest.ResponseRecorder, status int, code string) {
	t.Helper()

	if rec.Code != status {
		t.Fatalf("expected status %d, got %d", status, rec.Code)
	}
	var payload struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if payload.Error.Code != code {
		t.Fatalf("expected code %s, got %s", code, payload.Error.Code)
	}
}

type fakeAuthorizeClient struct {
	resp *rbacclient.AuthorizeResponse
	err  error
}

func (c fakeAuthorizeClient) Authorize(context.Context, rbacclient.AuthorizeRequest) (*rbacclient.AuthorizeResponse, error) {
	return c.resp, c.err
}

func (c fakeAuthorizeClient) SyncIdentity(context.Context, rbacclient.SyncIdentityRequest) (*rbacclient.SyncIdentityResponse, error) {
	return nil, nil
}

func (c fakeAuthorizeClient) IntrospectSession(context.Context, string) (*rbacclient.IntrospectSessionResponse, error) {
	return nil, nil
}

func (c fakeAuthorizeClient) Close() error {
	return nil
}
