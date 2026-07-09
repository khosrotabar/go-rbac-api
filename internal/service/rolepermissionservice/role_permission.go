package rolepermissionservice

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

func (s Service) AssignPermissionToRole(ctx context.Context, req param.AssignPermissionToRoleRequest) (*param.RolePermissionResponse, error) {
	// Request validation is handled before service layer by handlers using pkg/validator.
	if _, err := s.roleRepo.GetByID(ctx, req.RoleID); err != nil {
		return nil, mapNotFound("role not found", err)
	}
	if _, err := s.permissionRepo.GetByID(ctx, req.PermissionID); err != nil {
		return nil, mapNotFound("permission not found", err)
	}

	existing, err := s.rolePermissionRepo.GetByRoleAndPermission(ctx, req.RoleID, req.PermissionID)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	if err == nil && existing.IsActive {
		return nil, serviceerror.NewConflict("permission is already assigned to role", nil)
	}

	rolePermission := &model.RolePermission{
		RoleID:       req.RoleID,
		PermissionID: req.PermissionID,
		IsActive:     true,
		GrantedBy:    req.GrantedBy,
		Metadata:     jsonDefault(req.Metadata),
	}

	if err := s.rolePermissionRepo.Create(ctx, rolePermission); err != nil {
		return nil, err
	}
	s.audit(ctx, param.CreateAuditLogRequest{
		EventType:  "role_permission.assigned",
		TargetType: "role_permission",
		TargetID:   &rolePermission.ID,
		Service:    "rbac",
		Resource:   "role_permissions",
		Action:     "assign",
		Reason:     "permission assigned to role",
		Metadata: auditservice.SafeMetadata(map[string]any{
			"role_id":       req.RoleID.String(),
			"permission_id": req.PermissionID.String(),
		}),
	})

	return toRolePermissionResponse(rolePermission), nil
}

func (s Service) RemovePermissionFromRole(ctx context.Context, req param.RemovePermissionFromRoleRequest) error {
	rolePermission, err := s.rolePermissionRepo.GetByRoleAndPermission(ctx, req.RoleID, req.PermissionID)
	if err != nil {
		return mapNotFound("role permission assignment not found", err)
	}

	if err := s.rolePermissionRepo.DeleteByRoleAndPermission(ctx, req.RoleID, req.PermissionID); err != nil {
		return err
	}
	s.audit(ctx, param.CreateAuditLogRequest{
		EventType:  "role_permission.removed",
		TargetType: "role_permission",
		TargetID:   &rolePermission.ID,
		Service:    "rbac",
		Resource:   "role_permissions",
		Action:     "remove",
		Reason:     "permission removed from role",
		Metadata: auditservice.SafeMetadata(map[string]any{
			"role_id":       req.RoleID.String(),
			"permission_id": req.PermissionID.String(),
		}),
	})

	return nil
}

func (s Service) ListRolePermissions(ctx context.Context, roleID uuid.UUID) ([]param.RolePermissionResponse, error) {
	if _, err := s.roleRepo.GetByID(ctx, roleID); err != nil {
		return nil, mapNotFound("role not found", err)
	}

	rolePermissions, err := s.rolePermissionRepo.ListByRoleID(ctx, roleID)
	if err != nil {
		return nil, err
	}

	return toRolePermissionResponses(rolePermissions), nil
}

func toRolePermissionResponse(rolePermission *model.RolePermission) *param.RolePermissionResponse {
	return &param.RolePermissionResponse{
		ID:           rolePermission.ID,
		RoleID:       rolePermission.RoleID,
		PermissionID: rolePermission.PermissionID,
		IsActive:     rolePermission.IsActive,
		GrantedBy:    rolePermission.GrantedBy,
		Metadata:     rolePermission.Metadata,
		CreatedAt:    rolePermission.CreatedAt,
		UpdatedAt:    rolePermission.UpdatedAt,
	}
}

func toRolePermissionResponses(rolePermissions []model.RolePermission) []param.RolePermissionResponse {
	responses := make([]param.RolePermissionResponse, 0, len(rolePermissions))
	for i := range rolePermissions {
		responses = append(responses, *toRolePermissionResponse(&rolePermissions[i]))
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
