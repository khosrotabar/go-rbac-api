package identityservice

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/khosrotabar/go-rbac-api/internal/model"
	"github.com/khosrotabar/go-rbac-api/internal/param"
	"github.com/khosrotabar/go-rbac-api/internal/service/auditservice"
	"github.com/khosrotabar/go-rbac-api/internal/service/serviceerror"
	"gorm.io/gorm"
)

func (s Service) SyncIdentity(ctx context.Context, req param.SyncIdentityRequest) (*param.SyncIdentityResponse, error) {
	req = normalizeRequest(req)
	if err := validateRequest(req); err != nil {
		return nil, err
	}

	user, err := s.repo.GetByExternalSubject(ctx, req.IdentityProvider, req.Subject)
	if err == nil {
		applyIdentityProfile(user, req)
		if err := s.repo.Update(ctx, user); err != nil {
			return nil, err
		}
		s.auditIdentity(ctx, "identity.sync.updated", user, req, "identity profile updated")

		return &param.SyncIdentityResponse{User: toUserResponse(user), Created: false}, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	user, err = s.repo.GetByEmail(ctx, req.Email)
	if err == nil {
		if hasExternalIdentity(user) && !matchesExternalIdentity(user, req.IdentityProvider, req.Subject) {
			s.auditIdentity(ctx, "identity.sync.conflict", user, req, "email is already linked to another external identity")
			return nil, serviceerror.NewConflict(
				"email is already linked to another external identity",
				fmt.Errorf("email %s is already linked", req.Email),
			)
		}

		applyIdentityProfile(user, req)
		if err := s.repo.Update(ctx, user); err != nil {
			return nil, err
		}
		s.auditIdentity(ctx, "identity.sync.linked", user, req, "identity linked to existing user")

		return &param.SyncIdentityResponse{User: toUserResponse(user), Created: false}, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	user = &model.User{
		Email:            req.Email,
		Username:         req.Username,
		PasswordHash:     nil,
		IdentityProvider: req.IdentityProvider,
		ExternalSubject:  stringPointer(req.Subject),
		FirstName:        req.FirstName,
		LastName:         req.LastName,
		IsActive:         true,
		IsVerified:       boolDefault(req.IsVerified, false),
	}
	if err := s.repo.Create(ctx, user); err != nil {
		return nil, err
	}
	s.auditIdentity(ctx, "identity.sync.created", user, req, "identity user created")

	return &param.SyncIdentityResponse{User: toUserResponse(user), Created: true}, nil
}

func normalizeRequest(req param.SyncIdentityRequest) param.SyncIdentityRequest {
	req.IdentityProvider = normalizeKey(req.IdentityProvider)
	req.Subject = strings.TrimSpace(req.Subject)
	req.Email = normalizeKey(req.Email)
	req.Username = strings.TrimSpace(req.Username)
	req.FirstName = strings.TrimSpace(req.FirstName)
	req.LastName = strings.TrimSpace(req.LastName)

	return req
}

func validateRequest(req param.SyncIdentityRequest) error {
	if req.IdentityProvider == "" {
		return serviceerror.NewValidation("identity_provider is required", nil)
	}
	if req.Subject == "" {
		return serviceerror.NewValidation("subject is required", nil)
	}
	if req.Email == "" {
		return serviceerror.NewValidation("email is required", nil)
	}

	return nil
}

func applyIdentityProfile(user *model.User, req param.SyncIdentityRequest) {
	user.IdentityProvider = req.IdentityProvider
	user.ExternalSubject = stringPointer(req.Subject)
	user.Email = req.Email
	if req.Username != "" {
		user.Username = req.Username
	}
	if req.FirstName != "" {
		user.FirstName = req.FirstName
	}
	if req.LastName != "" {
		user.LastName = req.LastName
	}
	if req.IsVerified != nil {
		user.IsVerified = *req.IsVerified
	}
}

func hasExternalIdentity(user *model.User) bool {
	return user.ExternalSubject != nil && *user.ExternalSubject != ""
}

func matchesExternalIdentity(user *model.User, identityProvider string, subject string) bool {
	return user.IdentityProvider == identityProvider && user.ExternalSubject != nil && *user.ExternalSubject == subject
}

func toUserResponse(user *model.User) param.UserResponse {
	return param.UserResponse{
		ID:               user.ID,
		Email:            user.Email,
		Username:         user.Username,
		IdentityProvider: user.IdentityProvider,
		ExternalSubject:  stringValue(user.ExternalSubject),
		FirstName:        user.FirstName,
		LastName:         user.LastName,
		IsActive:         user.IsActive,
		IsVerified:       user.IsVerified,
		LastLoginAt:      user.LastLoginAt,
		CreatedAt:        user.CreatedAt,
		UpdatedAt:        user.UpdatedAt,
	}
}

func normalizeKey(value string) string {
	return strings.ToLower(strings.TrimSpace(value))
}

func boolDefault(value *bool, fallback bool) bool {
	if value == nil {
		return fallback
	}

	return *value
}

func stringPointer(value string) *string {
	return &value
}

func stringValue(value *string) string {
	if value == nil {
		return ""
	}

	return *value
}

func (s Service) auditIdentity(ctx context.Context, eventType string, user *model.User, req param.SyncIdentityRequest, reason string) {
	s.audit(ctx, param.CreateAuditLogRequest{
		ActorUserID: &user.ID,
		EventType:   eventType,
		TargetType:  "user",
		TargetID:    &user.ID,
		Service:     "rbac",
		Resource:    "identities",
		Action:      "sync",
		Reason:      reason,
		Metadata: auditservice.SafeMetadata(map[string]any{
			"identity_provider": req.IdentityProvider,
			"subject":           req.Subject,
			"email":             req.Email,
			"username":          req.Username,
		}),
	})
}
