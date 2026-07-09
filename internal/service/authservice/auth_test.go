package authservice

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/khosrotabar/go-rbac-api/internal/model"
	"github.com/khosrotabar/go-rbac-api/internal/param"
	"github.com/khosrotabar/go-rbac-api/internal/service/serviceerror"
	"github.com/khosrotabar/go-rbac-api/pkg/password"
	appsession "github.com/khosrotabar/go-rbac-api/pkg/session"
	"gorm.io/gorm"
)

func TestLoginFailsForWrongPassword(t *testing.T) {
	service, sessions := newTestAuthService(t, true)

	_, err := service.Login(context.Background(), param.LoginRequest{
		Email:    "finance@example.com",
		Password: "wrong-password",
	})
	if err == nil {
		t.Fatal("expected error")
	}
	assertServiceErrorCode(t, err, serviceerror.ErrForbidden)
	if len(sessions.byHash) != 0 {
		t.Fatal("expected no session to be created")
	}
}

func TestLoginFailsForInactiveUser(t *testing.T) {
	service, _ := newTestAuthService(t, false)

	_, err := service.Login(context.Background(), param.LoginRequest{
		Email:    "finance@example.com",
		Password: "Finance@123456!",
	})
	if err == nil {
		t.Fatal("expected error")
	}
	assertServiceErrorCode(t, err, serviceerror.ErrForbidden)
}

func TestLoginSucceedsAndReturnsSession(t *testing.T) {
	service, sessions := newTestAuthService(t, true)

	resp, err := service.Login(context.Background(), param.LoginRequest{
		Email:    "finance@example.com",
		Password: "Finance@123456!",
	})
	if err != nil {
		t.Fatalf("login: %v", err)
	}
	if resp == nil || !strings.HasPrefix(resp.Session, "rbac_sess_") {
		t.Fatalf("expected generated session, got %+v", resp)
	}
	if len(sessions.byHash) != 1 {
		t.Fatalf("expected one created session, got %d", len(sessions.byHash))
	}
}

func TestRefreshFailsForInvalidSession(t *testing.T) {
	service, _ := newTestAuthService(t, true)

	_, err := service.RefreshSession(context.Background(), param.RefreshSessionRequest{Session: "rbac_sess_missing"})
	if err == nil {
		t.Fatal("expected error")
	}
	assertServiceErrorCode(t, err, serviceerror.ErrAuthInvalid)
}

func TestRefreshSucceedsForNormalUserSession(t *testing.T) {
	service, sessions := newTestAuthService(t, true)

	loginResp, err := service.Login(context.Background(), param.LoginRequest{
		Email:    "finance@example.com",
		Password: "Finance@123456!",
	})
	if err != nil {
		t.Fatalf("login: %v", err)
	}

	refreshResp, err := service.RefreshSession(context.Background(), param.RefreshSessionRequest{Session: loginResp.Session})
	if err != nil {
		t.Fatalf("refresh: %v", err)
	}
	if refreshResp == nil || !strings.HasPrefix(refreshResp.Session, "rbac_sess_") {
		t.Fatalf("expected refreshed session, got %+v", refreshResp)
	}
	if refreshResp.Session == loginResp.Session {
		t.Fatal("expected refresh to return a new session")
	}
	if len(sessions.byHash) != 2 {
		t.Fatalf("expected old and new sessions, got %d", len(sessions.byHash))
	}
}

func TestIntrospectFailsForInvalidSession(t *testing.T) {
	service, _ := newTestAuthService(t, true)

	_, err := service.IntrospectSession(context.Background(), param.IntrospectSessionRequest{Session: "rbac_sess_missing"})
	if err == nil {
		t.Fatal("expected error")
	}
	assertServiceErrorCode(t, err, serviceerror.ErrAuthInvalid)
}

func newTestAuthService(t *testing.T, active bool) (Service, *fakeSessionRepository) {
	t.Helper()

	hash, err := password.Hash("Finance@123456!")
	if err != nil {
		t.Fatalf("hash password: %v", err)
	}
	subject := "demo-finance-sub"
	user := &model.User{
		ID:               uuid.New(),
		Email:            "finance@example.com",
		Username:         "finance",
		PasswordHash:     &hash,
		IdentityProvider: "local",
		ExternalSubject:  &subject,
		IsActive:         active,
		IsVerified:       true,
	}

	users := &fakeUserRepository{
		byEmail: map[string]*model.User{user.Email: user},
		byID:    map[uuid.UUID]*model.User{user.ID: user},
	}
	sessions := &fakeSessionRepository{
		byID:   make(map[uuid.UUID]*model.AuthSession),
		byHash: make(map[string]*model.AuthSession),
	}

	return New(users, sessions, nil, "test-secret", "test-issuer", 15*time.Minute, 7*24*time.Hour), sessions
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
	byEmail map[string]*model.User
	byID    map[uuid.UUID]*model.User
}

func (r *fakeUserRepository) GetByEmail(_ context.Context, email string) (*model.User, error) {
	user, ok := r.byEmail[email]
	if !ok {
		return nil, gorm.ErrRecordNotFound
	}

	return user, nil
}

func (r *fakeUserRepository) GetByID(_ context.Context, id uuid.UUID) (*model.User, error) {
	user, ok := r.byID[id]
	if !ok {
		return nil, gorm.ErrRecordNotFound
	}

	return user, nil
}

type fakeSessionRepository struct {
	byID   map[uuid.UUID]*model.AuthSession
	byHash map[string]*model.AuthSession
}

func (r *fakeSessionRepository) Create(_ context.Context, session *model.AuthSession) error {
	if session.ID == uuid.Nil {
		session.ID = uuid.New()
	}
	r.byID[session.ID] = session
	r.byHash[session.SessionHash] = session
	return nil
}

func (r *fakeSessionRepository) GetByID(_ context.Context, id uuid.UUID) (*model.AuthSession, error) {
	session, ok := r.byID[id]
	if !ok {
		return nil, gorm.ErrRecordNotFound
	}

	return session, nil
}

func (r *fakeSessionRepository) GetBySessionHash(_ context.Context, sessionHash string) (*model.AuthSession, error) {
	session, ok := r.byHash[appsession.Hash(sessionHash)]
	if ok {
		return session, nil
	}
	session, ok = r.byHash[sessionHash]
	if !ok {
		return nil, gorm.ErrRecordNotFound
	}

	return session, nil
}

func (r *fakeSessionRepository) ListByUserID(_ context.Context, userID uuid.UUID, _ int, _ int) ([]model.AuthSession, int64, error) {
	items := make([]model.AuthSession, 0)
	for _, session := range r.byID {
		if session.UserID == userID {
			items = append(items, *session)
		}
	}

	return items, int64(len(items)), nil
}

func (r *fakeSessionRepository) UpdateLastUsedAt(_ context.Context, id uuid.UUID, t time.Time) error {
	session, ok := r.byID[id]
	if !ok {
		return gorm.ErrRecordNotFound
	}
	session.LastUsedAt = &t
	return nil
}

func (r *fakeSessionRepository) Revoke(_ context.Context, id uuid.UUID, revokedAt time.Time) error {
	session, ok := r.byID[id]
	if !ok {
		return gorm.ErrRecordNotFound
	}
	session.RevokedAt = &revokedAt
	return nil
}

func (r *fakeSessionRepository) RevokeAllByUserID(_ context.Context, userID uuid.UUID, revokedAt time.Time) error {
	for _, session := range r.byID {
		if session.UserID == userID {
			session.RevokedAt = &revokedAt
		}
	}

	return nil
}

func (r *fakeSessionRepository) RevokeAllByUserIDExcept(_ context.Context, userID uuid.UUID, exceptSessionID uuid.UUID, revokedAt time.Time) error {
	for _, session := range r.byID {
		if session.UserID == userID && session.ID != exceptSessionID {
			session.RevokedAt = &revokedAt
		}
	}

	return nil
}

func (r *fakeSessionRepository) Replace(_ context.Context, oldSessionID uuid.UUID, newSessionID uuid.UUID, revokedAt time.Time) error {
	session, ok := r.byID[oldSessionID]
	if !ok {
		return gorm.ErrRecordNotFound
	}
	session.RevokedAt = &revokedAt
	session.ReplacedBySessionID = &newSessionID
	return nil
}
