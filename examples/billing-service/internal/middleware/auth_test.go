package middleware

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/khosrotabar/go-rbac-api/pkg/rbacclient"
)

func TestFakeAuthRequiresSessionOrFakeHeaders(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/api/v1/invoices", nil)
	rec := httptest.NewRecorder()

	FakeAuth(nil, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Fatal("handler should not be called")
	})).ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", rec.Code)
	}
}

func TestFakeAuthRequiresBothFakeHeaders(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/api/v1/invoices", nil)
	req.Header.Set("X-Identity-Provider", "local")
	rec := httptest.NewRecorder()

	FakeAuth(nil, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Fatal("handler should not be called")
	})).ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", rec.Code)
	}
}

func TestFakeAuthAllowsExplicitFakeHeaders(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/api/v1/invoices", nil)
	req.Header.Set("X-Identity-Provider", "local")
	req.Header.Set("X-User-Subject", "demo-finance-sub")
	rec := httptest.NewRecorder()

	FakeAuth(nil, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		identity, ok := IdentityFromContext(r.Context())
		if !ok {
			t.Fatal("expected identity in context")
		}
		if identity.IdentityProvider != "local" || identity.Subject != "demo-finance-sub" {
			t.Fatalf("unexpected identity: %+v", identity)
		}
		w.WriteHeader(http.StatusNoContent)
	})).ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("expected 204, got %d", rec.Code)
	}
}

func TestFakeAuthExpiredSessionResponse(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/api/v1/invoices", nil)
	req.Header.Set("Authorization", "rbac_sess_expired")
	rec := httptest.NewRecorder()

	FakeAuth(fakeIntrospectClient{err: &rbacclient.Error{StatusCode: http.StatusUnauthorized}}, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Fatal("handler should not be called")
	})).ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", rec.Code)
	}
}

type fakeIntrospectClient struct {
	err error
}

func (c fakeIntrospectClient) Authorize(context.Context, rbacclient.AuthorizeRequest) (*rbacclient.AuthorizeResponse, error) {
	return nil, errors.New("not implemented")
}

func (c fakeIntrospectClient) SyncIdentity(context.Context, rbacclient.SyncIdentityRequest) (*rbacclient.SyncIdentityResponse, error) {
	return nil, errors.New("not implemented")
}

func (c fakeIntrospectClient) IntrospectSession(context.Context, string) (*rbacclient.IntrospectSessionResponse, error) {
	return nil, c.err
}

func (c fakeIntrospectClient) Close() error {
	return nil
}
