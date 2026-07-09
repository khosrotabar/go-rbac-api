package authservice

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/khosrotabar/go-rbac-api/internal/model"
	"github.com/khosrotabar/go-rbac-api/internal/param"
	"github.com/khosrotabar/go-rbac-api/internal/service/auditservice"
	"github.com/khosrotabar/go-rbac-api/internal/service/serviceerror"
	appjwt "github.com/khosrotabar/go-rbac-api/pkg/jwt"
	"github.com/khosrotabar/go-rbac-api/pkg/password"
	appsession "github.com/khosrotabar/go-rbac-api/pkg/session"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

var emptyMetadata = datatypes.JSON([]byte("{}"))

func (s Service) Login(ctx context.Context, req param.LoginRequest) (*param.SessionResponse, error) {
	req.Email = normalizeKey(req.Email)
	req.Password = strings.TrimSpace(req.Password)
	if req.Email == "" || req.Password == "" {
		s.auditAuth(ctx, "auth.login.failed", nil, nil, false, "email and password are required", req.IPAddress, req.UserAgent, map[string]any{
			"email": req.Email,
		})
		return nil, serviceerror.NewValidation("email and password are required", nil)
	}

	user, err := s.userRepo.GetByEmail(ctx, req.Email)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			s.auditAuth(ctx, "auth.login.failed", nil, nil, false, "invalid email or password", req.IPAddress, req.UserAgent, map[string]any{
				"email": req.Email,
			})
			return nil, serviceerror.NewForbidden("invalid email or password", nil)
		}
		return nil, err
	}
	if !user.IsActive {
		s.auditAuth(ctx, "auth.login.failed", &user.ID, &user.ID, false, "user is inactive", req.IPAddress, req.UserAgent, map[string]any{
			"email": user.Email,
		})
		return nil, serviceerror.NewForbidden("user is inactive", nil)
	}
	if user.PasswordHash == nil || *user.PasswordHash == "" {
		s.auditAuth(ctx, "auth.login.failed", &user.ID, &user.ID, false, "local password login is not available for this user", req.IPAddress, req.UserAgent, map[string]any{
			"email": user.Email,
		})
		return nil, serviceerror.NewForbidden("local password login is not available for this user", nil)
	}
	if !password.Verify(*user.PasswordHash, req.Password) {
		s.auditAuth(ctx, "auth.login.failed", &user.ID, &user.ID, false, "invalid email or password", req.IPAddress, req.UserAgent, map[string]any{
			"email": user.Email,
		})
		return nil, serviceerror.NewForbidden("invalid email or password", nil)
	}

	plainSession, authSession, err := s.newAuthSession(*user, time.Now().Add(s.refreshTokenTTL), req.IPAddress, req.UserAgent)
	if err != nil {
		return nil, err
	}
	if err := s.sessionRepo.Create(ctx, authSession); err != nil {
		return nil, err
	}
	s.auditAuth(ctx, "auth.login.success", &user.ID, &authSession.ID, true, "login successful", req.IPAddress, req.UserAgent, map[string]any{
		"email": user.Email,
	})

	return &param.SessionResponse{Session: plainSession}, nil
}

func (s Service) AuthenticateSession(ctx context.Context, plainSession string) (*param.AuthenticatedAdminSession, error) {
	plainSession = strings.TrimSpace(plainSession)
	if plainSession == "" {
		return nil, serviceerror.NewAuthInvalid("invalid session", nil)
	}

	authSession, err := s.sessionRepo.GetBySessionHash(ctx, appsession.Hash(plainSession))
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, serviceerror.NewAuthInvalid("invalid session", nil)
		}
		return nil, err
	}

	now := time.Now()
	if authSession.RevokedAt != nil {
		return nil, serviceerror.NewAuthInvalid("invalid session", nil)
	}
	if authSession.AccessExpiresAt.Before(now) {
		return nil, serviceerror.NewAccessExpired("access session expired", nil)
	}
	if authSession.RefreshExpiresAt.Before(now) {
		return nil, serviceerror.NewSessionExpired("session expired, login required", nil)
	}

	user, err := s.userRepo.GetByID(ctx, authSession.UserID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, serviceerror.NewAuthInvalid("invalid session", nil)
		}
		return nil, err
	}
	if !user.IsActive {
		return nil, serviceerror.NewForbidden("user is inactive", nil)
	}
	if err := s.sessionRepo.UpdateLastUsedAt(ctx, authSession.ID, now); err != nil {
		return nil, err
	}

	return toAuthenticatedAdminSession(authSession.ID, user), nil
}

func (s Service) IntrospectSession(ctx context.Context, req param.IntrospectSessionRequest) (*param.IntrospectSessionResponse, error) {
	plainSession := strings.TrimSpace(req.Session)
	if plainSession == "" {
		return nil, serviceerror.NewAuthInvalid("invalid session", nil)
	}

	authSession, err := s.sessionRepo.GetBySessionHash(ctx, appsession.Hash(plainSession))
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, serviceerror.NewAuthInvalid("invalid session", nil)
		}
		return nil, err
	}

	now := time.Now()
	if authSession.RevokedAt != nil {
		return nil, serviceerror.NewAuthInvalid("invalid session", nil)
	}
	if authSession.AccessExpiresAt.Before(now) {
		return nil, serviceerror.NewAccessExpired("access session expired", nil)
	}
	if authSession.RefreshExpiresAt.Before(now) {
		return nil, serviceerror.NewSessionExpired("session expired, login required", nil)
	}

	user, err := s.userRepo.GetByID(ctx, authSession.UserID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, serviceerror.NewAuthInvalid("invalid session", nil)
		}
		return nil, err
	}
	if !user.IsActive {
		return nil, serviceerror.NewForbidden("user is inactive", nil)
	}
	if err := s.sessionRepo.UpdateLastUsedAt(ctx, authSession.ID, now); err != nil {
		return nil, err
	}

	return toIntrospectSessionResponse(user), nil
}

func (s Service) RefreshSession(ctx context.Context, req param.RefreshSessionRequest) (*param.SessionResponse, error) {
	req.Session = strings.TrimSpace(req.Session)
	if req.Session == "" {
		s.auditAuth(ctx, "auth.refresh.failed", nil, nil, false, "invalid session", req.IPAddress, req.UserAgent, nil)
		return nil, serviceerror.NewAuthInvalid("invalid session", nil)
	}

	oldSession, err := s.sessionRepo.GetBySessionHash(ctx, appsession.Hash(req.Session))
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			s.auditAuth(ctx, "auth.refresh.failed", nil, nil, false, "invalid session", req.IPAddress, req.UserAgent, nil)
			return nil, serviceerror.NewAuthInvalid("invalid session", nil)
		}
		return nil, err
	}

	now := time.Now()
	if oldSession.RevokedAt != nil {
		s.auditAuth(ctx, "auth.refresh.failed", &oldSession.UserID, &oldSession.ID, false, "invalid session", req.IPAddress, req.UserAgent, nil)
		return nil, serviceerror.NewAuthInvalid("invalid session", nil)
	}
	if oldSession.RefreshExpiresAt.Before(now) {
		if err := s.sessionRepo.Revoke(ctx, oldSession.ID, now); err != nil {
			return nil, err
		}
		s.auditAuth(ctx, "auth.refresh.failed", &oldSession.UserID, &oldSession.ID, false, "refresh session expired", req.IPAddress, req.UserAgent, nil)
		return nil, serviceerror.NewRefreshExpired("refresh session expired, login required", nil)
	}

	user, err := s.userRepo.GetByID(ctx, oldSession.UserID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			s.auditAuth(ctx, "auth.refresh.failed", &oldSession.UserID, &oldSession.ID, false, "invalid session user", req.IPAddress, req.UserAgent, nil)
			return nil, serviceerror.NewAuthInvalid("invalid session", nil)
		}
		return nil, err
	}
	if !user.IsActive {
		s.auditAuth(ctx, "auth.refresh.failed", &user.ID, &oldSession.ID, false, "user is inactive", req.IPAddress, req.UserAgent, nil)
		return nil, serviceerror.NewForbidden("user is inactive", nil)
	}

	plainSession, newSession, err := s.newAuthSession(*user, oldSession.RefreshExpiresAt, req.IPAddress, req.UserAgent)
	if err != nil {
		return nil, err
	}
	if err := s.sessionRepo.Create(ctx, newSession); err != nil {
		return nil, err
	}
	if err := s.sessionRepo.Replace(ctx, oldSession.ID, newSession.ID, now); err != nil {
		return nil, err
	}
	s.auditAuth(ctx, "auth.refresh.success", &user.ID, &oldSession.ID, true, "session refreshed", req.IPAddress, req.UserAgent, map[string]any{
		"new_session_id": newSession.ID.String(),
	})

	return &param.SessionResponse{Session: plainSession}, nil
}

func (s Service) Logout(ctx context.Context, req param.LogoutRequest) error {
	if req.SessionID == uuid.Nil {
		return serviceerror.NewValidation("session_id is required", nil)
	}

	if err := s.sessionRepo.Revoke(ctx, req.SessionID, time.Now()); err != nil {
		return err
	}
	s.audit(ctx, param.CreateAuditLogRequest{
		EventType:  "auth.logout",
		TargetType: "auth_session",
		TargetID:   &req.SessionID,
		Service:    "rbac",
		Resource:   "auth_sessions",
		Action:     "logout",
		Reason:     "session logged out",
	})

	return nil
}

func (s Service) ListMySessions(ctx context.Context, req param.ListMySessionsRequest) (*param.ListMySessionsResponse, error) {
	if req.UserID == uuid.Nil {
		return nil, serviceerror.NewValidation("user_id is required", nil)
	}

	limit, offset := normalizePagination(req.Limit, req.Offset)
	sessions, total, err := s.sessionRepo.ListByUserID(ctx, req.UserID, limit, offset)
	if err != nil {
		return nil, err
	}

	return &param.ListMySessionsResponse{
		Items:  toSessionItemResponses(sessions),
		Total:  total,
		Limit:  limit,
		Offset: offset,
	}, nil
}

func (s Service) RevokeMySession(ctx context.Context, req param.RevokeSessionRequest) error {
	if req.UserID == uuid.Nil {
		return serviceerror.NewValidation("user_id is required", nil)
	}
	if req.SessionID == uuid.Nil {
		return serviceerror.NewValidation("session_id is required", nil)
	}

	authSession, err := s.sessionRepo.GetByID(ctx, req.SessionID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return serviceerror.NewNotFound("session not found", err)
		}
		return err
	}
	if authSession.UserID != req.UserID {
		return serviceerror.NewForbidden("session does not belong to current user", nil)
	}

	if err := s.sessionRepo.Revoke(ctx, req.SessionID, time.Now()); err != nil {
		return err
	}
	s.audit(ctx, param.CreateAuditLogRequest{
		ActorUserID: &req.UserID,
		EventType:   "auth.session.revoked",
		TargetType:  "auth_session",
		TargetID:    &req.SessionID,
		Service:     "rbac",
		Resource:    "auth_sessions",
		Action:      "revoke",
		Reason:      "session revoked",
	})

	return nil
}

func (s Service) LogoutAll(ctx context.Context, req param.LogoutAllRequest) error {
	if req.UserID == uuid.Nil {
		return serviceerror.NewValidation("user_id is required", nil)
	}

	now := time.Now()
	if req.KeepCurrent {
		if req.CurrentSessionID == uuid.Nil {
			return serviceerror.NewValidation("current_session_id is required", nil)
		}
		if err := s.sessionRepo.RevokeAllByUserIDExcept(ctx, req.UserID, req.CurrentSessionID, now); err != nil {
			return err
		}
		s.auditLogoutAll(ctx, req)
		return nil
	}

	if err := s.sessionRepo.RevokeAllByUserID(ctx, req.UserID, now); err != nil {
		return err
	}
	s.auditLogoutAll(ctx, req)

	return nil
}

func (s Service) newAuthSession(user model.User, refreshExpiresAt time.Time, ipAddress string, userAgent string) (string, *model.AuthSession, error) {
	accessToken, accessExpiresAt, accessJTI, err := appjwt.GenerateToken(user, "access", s.jwtSecret, s.issuer, s.accessTokenTTL)
	if err != nil {
		return "", nil, err
	}
	refreshTTL := time.Until(refreshExpiresAt)
	if refreshTTL <= 0 {
		refreshTTL = time.Nanosecond
	}
	refreshToken, _, refreshJTI, err := appjwt.GenerateToken(user, "refresh", s.jwtSecret, s.issuer, refreshTTL)
	if err != nil {
		return "", nil, err
	}
	plainSession, err := appsession.Generate()
	if err != nil {
		return "", nil, err
	}

	return plainSession, &model.AuthSession{
		UserID:           user.ID,
		SessionHash:      appsession.Hash(plainSession),
		AccessTokenHash:  appsession.Hash(accessToken),
		RefreshTokenHash: appsession.Hash(refreshToken),
		AccessJTI:        accessJTI,
		RefreshJTI:       refreshJTI,
		AccessExpiresAt:  accessExpiresAt,
		RefreshExpiresAt: refreshExpiresAt,
		IPAddress:        strings.TrimSpace(ipAddress),
		UserAgent:        strings.TrimSpace(userAgent),
		Metadata:         emptyMetadata,
	}, nil
}

func toAuthenticatedAdminSession(sessionID uuid.UUID, user *model.User) *param.AuthenticatedAdminSession {
	return &param.AuthenticatedAdminSession{
		SessionID:        sessionID,
		UserID:           user.ID,
		Email:            user.Email,
		Username:         user.Username,
		IdentityProvider: user.IdentityProvider,
		ExternalSubject:  stringValue(user.ExternalSubject),
	}
}

func toIntrospectSessionResponse(user *model.User) *param.IntrospectSessionResponse {
	identityProvider := user.IdentityProvider
	if identityProvider == "" {
		identityProvider = "local"
	}
	subject := stringValue(user.ExternalSubject)
	if subject == "" {
		subject = user.ID.String()
	}

	return &param.IntrospectSessionResponse{
		UserID:           user.ID.String(),
		Email:            user.Email,
		Username:         user.Username,
		IdentityProvider: identityProvider,
		Subject:          subject,
		IsActive:         user.IsActive,
		IsVerified:       user.IsVerified,
	}
}

func toSessionItemResponses(sessions []model.AuthSession) []param.SessionItemResponse {
	responses := make([]param.SessionItemResponse, 0, len(sessions))
	for i := range sessions {
		responses = append(responses, toSessionItemResponse(&sessions[i]))
	}

	return responses
}

func toSessionItemResponse(session *model.AuthSession) param.SessionItemResponse {
	return param.SessionItemResponse{
		ID:                  session.ID,
		AccessExpiresAt:     session.AccessExpiresAt,
		RefreshExpiresAt:    session.RefreshExpiresAt,
		RevokedAt:           session.RevokedAt,
		ReplacedBySessionID: session.ReplacedBySessionID,
		LastUsedAt:          session.LastUsedAt,
		IPAddress:           session.IPAddress,
		UserAgent:           session.UserAgent,
		CreatedAt:           session.CreatedAt,
		UpdatedAt:           session.UpdatedAt,
	}
}

func normalizePagination(limit int, offset int) (int, int) {
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	if offset < 0 {
		offset = 0
	}

	return limit, offset
}

func normalizeKey(value string) string {
	return strings.ToLower(strings.TrimSpace(value))
}

func stringValue(value *string) string {
	if value == nil {
		return ""
	}

	return *value
}

func (s Service) auditAuth(ctx context.Context, eventType string, actorUserID *uuid.UUID, targetID *uuid.UUID, allowed bool, reason string, ipAddress string, userAgent string, metadata map[string]any) {
	targetType := "auth_session"
	if eventType == "auth.login.failed" {
		targetType = "user"
	}

	s.audit(ctx, param.CreateAuditLogRequest{
		ActorUserID: actorUserID,
		EventType:   eventType,
		TargetType:  targetType,
		TargetID:    targetID,
		Service:     "rbac",
		Resource:    "auth_sessions",
		Action:      authEventAction(eventType),
		Allowed:     &allowed,
		Reason:      reason,
		IPAddress:   strings.TrimSpace(ipAddress),
		UserAgent:   strings.TrimSpace(userAgent),
		Metadata:    auditservice.SafeMetadata(metadata),
	})
}

func (s Service) auditLogoutAll(ctx context.Context, req param.LogoutAllRequest) {
	s.audit(ctx, param.CreateAuditLogRequest{
		ActorUserID: &req.UserID,
		EventType:   "auth.logout_all",
		TargetType:  "user",
		TargetID:    &req.UserID,
		Service:     "rbac",
		Resource:    "auth_sessions",
		Action:      "logout_all",
		Reason:      "user sessions revoked",
		Metadata: auditservice.SafeMetadata(map[string]any{
			"keep_current": req.KeepCurrent,
		}),
	})
}

func authEventAction(eventType string) string {
	switch eventType {
	case "auth.login.success", "auth.login.failed":
		return "login"
	case "auth.refresh.success", "auth.refresh.failed":
		return "refresh"
	default:
		return "authenticate"
	}
}
