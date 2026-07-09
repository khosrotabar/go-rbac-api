package userservice

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/khosrotabar/go-rbac-api/internal/model"
	"github.com/khosrotabar/go-rbac-api/internal/param"
	"github.com/khosrotabar/go-rbac-api/internal/repository/psgsql/pgsqluser"
	"github.com/khosrotabar/go-rbac-api/internal/service/auditservice"
	"github.com/khosrotabar/go-rbac-api/internal/service/serviceerror"
	"github.com/khosrotabar/go-rbac-api/pkg/password"
	"gorm.io/gorm"
)

func (s Service) CreateUser(ctx context.Context, req param.CreateUserRequest) (*param.UserResponse, error) {
	// Request validation is handled before service layer by handlers using pkg/validator.
	identityProvider := identityProviderDefault(req.IdentityProvider)
	if identityProvider == "local" && req.Password == "" {
		return nil, serviceerror.NewValidation("password is required", nil)
	}

	var passwordHash *string
	if req.Password != "" {
		hashed, err := password.Hash(req.Password)
		if err != nil {
			return nil, err
		}
		passwordHash = &hashed
	}

	user := &model.User{
		Email:            req.Email,
		Username:         req.Username,
		PasswordHash:     passwordHash,
		IdentityProvider: identityProvider,
		ExternalSubject:  optionalString(req.ExternalSubject),
		FirstName:        req.FirstName,
		LastName:         req.LastName,
		IsActive:         boolDefault(req.IsActive, true),
		IsVerified:       boolDefault(req.IsVerified, false),
	}

	if err := s.repo.Create(ctx, user); err != nil {
		return nil, err
	}
	s.audit(ctx, param.CreateAuditLogRequest{
		EventType:  "user.created",
		TargetType: "user",
		TargetID:   &user.ID,
		Service:    "rbac",
		Resource:   "users",
		Action:     "create",
		Reason:     "user created",
		Metadata: auditservice.SafeMetadata(map[string]any{
			"email":    user.Email,
			"username": user.Username,
		}),
	})

	return toUserResponse(user), nil
}

func (s Service) GetUserByID(ctx context.Context, id uuid.UUID) (*param.UserResponse, error) {
	user, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, mapNotFound("user not found", err)
	}

	return toUserResponse(user), nil
}

func (s Service) GetUserByEmail(ctx context.Context, email string) (*param.UserResponse, error) {
	user, err := s.repo.GetByEmail(ctx, email)
	if err != nil {
		return nil, mapNotFound("user not found", err)
	}

	return toUserResponse(user), nil
}

func (s Service) GetByExternalSubject(ctx context.Context, identityProvider string, subject string) (*param.UserResponse, error) {
	user, err := s.repo.GetByExternalSubject(ctx, identityProviderDefault(identityProvider), subject)
	if err != nil {
		return nil, mapNotFound("user not found", err)
	}

	return toUserResponse(user), nil
}

func (s Service) ListUsers(ctx context.Context, req param.ListUsersRequest) (*param.ListUsersResponse, error) {
	users, total, err := s.repo.List(ctx, pgsqluser.UserFilter{
		Search:   req.Search,
		Email:    req.Email,
		Username: req.Username,
		IsActive: req.IsActive,
		Limit:    req.Limit,
		Offset:   req.Offset,
	})
	if err != nil {
		return nil, err
	}

	return &param.ListUsersResponse{
		Items:  toUserResponses(users),
		Total:  total,
		Limit:  req.Limit,
		Offset: req.Offset,
	}, nil
}

func (s Service) UpdateUser(ctx context.Context, id uuid.UUID, req param.UpdateUserRequest) (*param.UserResponse, error) {
	user, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, mapNotFound("user not found", err)
	}

	if req.Email != nil {
		user.Email = *req.Email
	}
	if req.Username != nil {
		user.Username = *req.Username
	}
	if req.IdentityProvider != nil {
		user.IdentityProvider = identityProviderDefault(*req.IdentityProvider)
	}
	if req.ExternalSubject != nil {
		user.ExternalSubject = optionalString(*req.ExternalSubject)
	}
	if req.FirstName != nil {
		user.FirstName = *req.FirstName
	}
	if req.LastName != nil {
		user.LastName = *req.LastName
	}
	if req.IsActive != nil {
		user.IsActive = *req.IsActive
	}
	if req.IsVerified != nil {
		user.IsVerified = *req.IsVerified
	}

	if err := s.repo.Update(ctx, user); err != nil {
		return nil, err
	}
	s.audit(ctx, param.CreateAuditLogRequest{
		EventType:  "user.updated",
		TargetType: "user",
		TargetID:   &user.ID,
		Service:    "rbac",
		Resource:   "users",
		Action:     "update",
		Reason:     "user updated",
		Metadata: auditservice.SafeMetadata(map[string]any{
			"email":    user.Email,
			"username": user.Username,
		}),
	})

	return toUserResponse(user), nil
}

func (s Service) DeleteUser(ctx context.Context, id uuid.UUID) error {
	user, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return mapNotFound("user not found", err)
	}

	if err := s.repo.Delete(ctx, id); err != nil {
		return err
	}
	s.audit(ctx, param.CreateAuditLogRequest{
		EventType:  "user.deleted",
		TargetType: "user",
		TargetID:   &id,
		Service:    "rbac",
		Resource:   "users",
		Action:     "delete",
		Reason:     "user deleted",
		Metadata: auditservice.SafeMetadata(map[string]any{
			"email":    user.Email,
			"username": user.Username,
		}),
	})

	return nil
}

func toUserResponse(user *model.User) *param.UserResponse {
	return &param.UserResponse{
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

func identityProviderDefault(value string) string {
	if value == "" {
		return "local"
	}

	return value
}

func optionalString(value string) *string {
	if value == "" {
		return nil
	}

	return &value
}

func stringValue(value *string) string {
	if value == nil {
		return ""
	}

	return *value
}

func toUserResponses(users []model.User) []param.UserResponse {
	responses := make([]param.UserResponse, 0, len(users))
	for i := range users {
		responses = append(responses, *toUserResponse(&users[i]))
	}

	return responses
}

func boolDefault(value *bool, fallback bool) bool {
	if value == nil {
		return fallback
	}

	return *value
}

func mapNotFound(message string, err error) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return serviceerror.NewNotFound(message, err)
	}

	return err
}
