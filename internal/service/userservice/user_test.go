package userservice

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/khosrotabar/go-rbac-api/internal/model"
	"github.com/khosrotabar/go-rbac-api/internal/param"
	"github.com/khosrotabar/go-rbac-api/internal/repository/psgsql/pgsqluser"
	"github.com/khosrotabar/go-rbac-api/internal/service/serviceerror"
	"github.com/khosrotabar/go-rbac-api/pkg/password"
	"gorm.io/gorm"
)

func TestCreateLocalUserWithPasswordSucceeds(t *testing.T) {
	repo := &fakeUserRepository{}
	service := New(repo, nil)

	resp, err := service.CreateUser(context.Background(), param.CreateUserRequest{
		Email:     "postman-user@example.com",
		Username:  "postman_user",
		Password:  "Postman@123456!",
		FirstName: "Postman",
		LastName:  "User",
	})
	if err != nil {
		t.Fatalf("create user: %v", err)
	}
	if resp.IdentityProvider != "local" {
		t.Fatalf("expected default identity provider local, got %q", resp.IdentityProvider)
	}
	if resp.ExternalSubject != "" {
		t.Fatalf("expected empty external subject, got %q", resp.ExternalSubject)
	}
	if repo.created.PasswordHash == nil {
		t.Fatal("expected password hash to be stored")
	}
	if *repo.created.PasswordHash == "Postman@123456!" {
		t.Fatal("expected stored password hash to differ from plain password")
	}
	if !password.Verify(*repo.created.PasswordHash, "Postman@123456!") {
		t.Fatal("expected stored password hash to verify")
	}
}

func TestCreateLocalUserWithoutPasswordFails(t *testing.T) {
	service := New(&fakeUserRepository{}, nil)

	_, err := service.CreateUser(context.Background(), param.CreateUserRequest{
		Email:    "postman-user@example.com",
		Username: "postman_user",
	})
	if err == nil {
		t.Fatal("expected error")
	}
	assertServiceErrorCode(t, err, serviceerror.ErrValidation)
}

func TestCreateExternalUserWithoutPasswordSucceeds(t *testing.T) {
	repo := &fakeUserRepository{}
	service := New(repo, nil)

	resp, err := service.CreateUser(context.Background(), param.CreateUserRequest{
		Email:            "external@example.com",
		Username:         "external_user",
		IdentityProvider: "keycloak",
		ExternalSubject:  "keycloak-user-sub",
	})
	if err != nil {
		t.Fatalf("create external user: %v", err)
	}
	if resp.IdentityProvider != "keycloak" {
		t.Fatalf("expected keycloak identity provider, got %q", resp.IdentityProvider)
	}
	if resp.ExternalSubject != "keycloak-user-sub" {
		t.Fatalf("expected external subject, got %q", resp.ExternalSubject)
	}
	if repo.created.PasswordHash != nil {
		t.Fatal("expected no password hash for external user without password")
	}
}

func TestUserResponseDoesNotExposePasswordHash(t *testing.T) {
	repo := &fakeUserRepository{}
	service := New(repo, nil)

	resp, err := service.CreateUser(context.Background(), param.CreateUserRequest{
		Email:    "postman-user@example.com",
		Username: "postman_user",
		Password: "Postman@123456!",
	})
	if err != nil {
		t.Fatalf("create user: %v", err)
	}

	payload, err := json.Marshal(resp)
	if err != nil {
		t.Fatalf("marshal response: %v", err)
	}
	if strings.Contains(string(payload), "password") || strings.Contains(string(payload), "password_hash") {
		t.Fatalf("response exposes password data: %s", string(payload))
	}
}

func assertServiceErrorCode(t *testing.T, err error, code string) {
	t.Helper()

	var svcErr serviceerror.Error
	if !errors.As(err, &svcErr) {
		t.Fatalf("expected service error, got %T", err)
	}
	if svcErr.Code != code {
		t.Fatalf("expected code %s, got %s", code, svcErr.Code)
	}
}

type fakeUserRepository struct {
	created *model.User
}

func (r *fakeUserRepository) Create(_ context.Context, user *model.User) error {
	if user.ID == uuid.Nil {
		user.ID = uuid.New()
	}
	r.created = user
	return nil
}

func (r *fakeUserRepository) GetByID(_ context.Context, _ uuid.UUID) (*model.User, error) {
	return nil, gorm.ErrRecordNotFound
}

func (r *fakeUserRepository) GetByEmail(_ context.Context, _ string) (*model.User, error) {
	return nil, gorm.ErrRecordNotFound
}

func (r *fakeUserRepository) GetByUsername(_ context.Context, _ string) (*model.User, error) {
	return nil, gorm.ErrRecordNotFound
}

func (r *fakeUserRepository) GetByExternalSubject(_ context.Context, _ string, _ string) (*model.User, error) {
	return nil, gorm.ErrRecordNotFound
}

func (r *fakeUserRepository) List(_ context.Context, _ pgsqluser.UserFilter) ([]model.User, int64, error) {
	return nil, 0, nil
}

func (r *fakeUserRepository) Update(_ context.Context, user *model.User) error {
	r.created = user
	return nil
}

func (r *fakeUserRepository) Delete(_ context.Context, _ uuid.UUID) error {
	return nil
}
