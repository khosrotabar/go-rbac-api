package userroleservice

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/khosrotabar/go-rbac-api/internal/model"
	"github.com/khosrotabar/go-rbac-api/internal/param"
	"github.com/khosrotabar/go-rbac-api/internal/service/auditservice"
	"github.com/khosrotabar/go-rbac-api/internal/service/serviceerror"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

func (s Service) AssignRoleToUser(ctx context.Context, req param.AssignRoleToUserRequest) (*param.UserRoleResponse, error) {
	// Request validation is handled before service layer by handlers using pkg/validator.
	if _, err := s.userRepo.GetByID(ctx, req.UserID); err != nil {
		return nil, mapNotFound("user not found", err)
	}
	if _, err := s.roleRepo.GetByID(ctx, req.RoleID); err != nil {
		return nil, mapNotFound("role not found", err)
	}

	existing, err := s.userRoleRepo.GetByUserAndRole(ctx, req.UserID, req.RoleID)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	if err == nil && existing.IsActive {
		return nil, serviceerror.NewConflict("role is already assigned to user", nil)
	}

	userRole := &model.UserRole{
		UserID:     req.UserID,
		RoleID:     req.RoleID,
		IsActive:   true,
		AssignedBy: req.AssignedBy,
		ExpiresAt:  req.ExpiresAt,
		Metadata:   jsonDefault(req.Metadata),
	}

	if err := s.userRoleRepo.Create(ctx, userRole); err != nil {
		return nil, err
	}
	s.audit(ctx, param.CreateAuditLogRequest{
		EventType:  "user_role.assigned",
		TargetType: "user_role",
		TargetID:   &userRole.ID,
		Service:    "rbac",
		Resource:   "user_roles",
		Action:     "assign",
		Reason:     "role assigned to user",
		Metadata: auditservice.SafeMetadata(map[string]any{
			"user_id": req.UserID.String(),
			"role_id": req.RoleID.String(),
		}),
	})

	return toUserRoleResponse(userRole), nil
}

func (s Service) RemoveRoleFromUser(ctx context.Context, req param.RemoveRoleFromUserRequest) error {
	userRole, err := s.userRoleRepo.GetByUserAndRole(ctx, req.UserID, req.RoleID)
	if err != nil {
		return mapNotFound("user role assignment not found", err)
	}

	if err := s.userRoleRepo.DeleteByUserAndRole(ctx, req.UserID, req.RoleID); err != nil {
		return err
	}
	s.audit(ctx, param.CreateAuditLogRequest{
		EventType:  "user_role.removed",
		TargetType: "user_role",
		TargetID:   &userRole.ID,
		Service:    "rbac",
		Resource:   "user_roles",
		Action:     "remove",
		Reason:     "role removed from user",
		Metadata: auditservice.SafeMetadata(map[string]any{
			"user_id": req.UserID.String(),
			"role_id": req.RoleID.String(),
		}),
	})

	return nil
}

func (s Service) ListUserRoles(ctx context.Context, userID uuid.UUID) ([]param.UserRoleResponse, error) {
	if _, err := s.userRepo.GetByID(ctx, userID); err != nil {
		return nil, mapNotFound("user not found", err)
	}

	userRoles, err := s.userRoleRepo.ListByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	return toUserRoleResponses(userRoles), nil
}

func toUserRoleResponse(userRole *model.UserRole) *param.UserRoleResponse {
	return &param.UserRoleResponse{
		ID:         userRole.ID,
		UserID:     userRole.UserID,
		RoleID:     userRole.RoleID,
		IsActive:   userRole.IsActive,
		AssignedBy: userRole.AssignedBy,
		ExpiresAt:  userRole.ExpiresAt,
		Metadata:   userRole.Metadata,
		CreatedAt:  userRole.CreatedAt,
		UpdatedAt:  userRole.UpdatedAt,
	}
}

func toUserRoleResponses(userRoles []model.UserRole) []param.UserRoleResponse {
	responses := make([]param.UserRoleResponse, 0, len(userRoles))
	for i := range userRoles {
		responses = append(responses, *toUserRoleResponse(&userRoles[i]))
	}

	return responses
}

func jsonDefault(value datatypes.JSON) datatypes.JSON {
	if len(value) == 0 {
		return datatypes.JSON([]byte("{}"))
	}

	return value
}

func mapNotFound(message string, err error) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return serviceerror.NewNotFound(message, err)
	}

	return err
}
