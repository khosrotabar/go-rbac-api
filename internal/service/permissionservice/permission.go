package permissionservice

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"
	"github.com/khosrotabar/go-rbac-api/internal/model"
	"github.com/khosrotabar/go-rbac-api/internal/param"
	"github.com/khosrotabar/go-rbac-api/internal/repository/psgsql/pgsqlpermission"
	"github.com/khosrotabar/go-rbac-api/internal/service/auditservice"
	"github.com/khosrotabar/go-rbac-api/internal/service/serviceerror"
	"gorm.io/gorm"
)

func (s Service) CreatePermission(ctx context.Context, req param.CreatePermissionRequest) (*param.PermissionResponse, error) {
	// Request validation is handled before service layer by handlers using pkg/validator.
	service := normalizeService(req.Service)
	resource := normalizeKey(req.Resource)
	action := normalizeKey(req.Action)

	permission := &model.Permission{
		Service:     service,
		Resource:    resource,
		Action:      action,
		Name:        permissionName(service, resource, action),
		DisplayName: strings.TrimSpace(req.DisplayName),
		Description: strings.TrimSpace(req.Description),
		IsSystem:    req.IsSystem,
		IsActive:    boolDefault(req.IsActive, true),
	}

	if err := s.repo.Create(ctx, permission); err != nil {
		return nil, err
	}
	s.audit(ctx, param.CreateAuditLogRequest{
		EventType:  "permission.created",
		TargetType: "permission",
		TargetID:   &permission.ID,
		Service:    permission.Service,
		Resource:   permission.Resource,
		Action:     permission.Action,
		Reason:     "permission created",
		Metadata: auditservice.SafeMetadata(map[string]any{
			"name":         permission.Name,
			"display_name": permission.DisplayName,
			"is_system":    permission.IsSystem,
		}),
	})

	return toPermissionResponse(permission), nil
}

func (s Service) GetPermissionByID(ctx context.Context, id uuid.UUID) (*param.PermissionResponse, error) {
	permission, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, mapNotFound("permission not found", err)
	}

	return toPermissionResponse(permission), nil
}

func (s Service) GetPermissionByName(ctx context.Context, name string) (*param.PermissionResponse, error) {
	permission, err := s.repo.GetByName(ctx, strings.TrimSpace(name))
	if err != nil {
		return nil, mapNotFound("permission not found", err)
	}

	return toPermissionResponse(permission), nil
}

func (s Service) GetPermissionByParts(ctx context.Context, service string, resource string, action string) (*param.PermissionResponse, error) {
	permission, err := s.repo.GetByParts(ctx, normalizeService(service), normalizeKey(resource), normalizeKey(action))
	if err != nil {
		return nil, mapNotFound("permission not found", err)
	}

	return toPermissionResponse(permission), nil
}

func (s Service) ListPermissions(ctx context.Context, req param.ListPermissionsRequest) (*param.ListPermissionsResponse, error) {
	permissions, total, err := s.repo.List(ctx, pgsqlpermission.PermissionFilter{
		Search:   req.Search,
		Service:  normalizeOptionalKey(req.Service),
		Resource: normalizeOptionalKey(req.Resource),
		Action:   normalizeOptionalKey(req.Action),
		IsActive: req.IsActive,
		IsSystem: req.IsSystem,
		Limit:    req.Limit,
		Offset:   req.Offset,
	})
	if err != nil {
		return nil, err
	}

	return &param.ListPermissionsResponse{
		Items:  toPermissionResponses(permissions),
		Total:  total,
		Limit:  req.Limit,
		Offset: req.Offset,
	}, nil
}

func (s Service) UpdatePermission(ctx context.Context, id uuid.UUID, req param.UpdatePermissionRequest) (*param.PermissionResponse, error) {
	permission, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, mapNotFound("permission not found", err)
	}

	if req.DisplayName != nil {
		permission.DisplayName = strings.TrimSpace(*req.DisplayName)
	}
	if req.Description != nil {
		permission.Description = strings.TrimSpace(*req.Description)
	}
	if req.IsActive != nil {
		permission.IsActive = *req.IsActive
	}

	if err := s.repo.Update(ctx, permission); err != nil {
		return nil, err
	}
	s.audit(ctx, param.CreateAuditLogRequest{
		EventType:  "permission.updated",
		TargetType: "permission",
		TargetID:   &permission.ID,
		Service:    permission.Service,
		Resource:   permission.Resource,
		Action:     permission.Action,
		Reason:     "permission updated",
		Metadata: auditservice.SafeMetadata(map[string]any{
			"name":         permission.Name,
			"display_name": permission.DisplayName,
			"is_active":    permission.IsActive,
		}),
	})

	return toPermissionResponse(permission), nil
}

func (s Service) DeletePermission(ctx context.Context, id uuid.UUID) error {
	permission, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return mapNotFound("permission not found", err)
	}
	if permission.IsSystem {
		return serviceerror.NewSystemProtected("system permission cannot be deleted", nil)
	}

	if err := s.repo.Delete(ctx, id); err != nil {
		return err
	}
	s.audit(ctx, param.CreateAuditLogRequest{
		EventType:  "permission.deleted",
		TargetType: "permission",
		TargetID:   &id,
		Service:    permission.Service,
		Resource:   permission.Resource,
		Action:     permission.Action,
		Reason:     "permission deleted",
		Metadata: auditservice.SafeMetadata(map[string]any{
			"name": permission.Name,
		}),
	})

	return nil
}

func toPermissionResponse(permission *model.Permission) *param.PermissionResponse {
	return &param.PermissionResponse{
		ID:          permission.ID,
		Service:     permission.Service,
		Resource:    permission.Resource,
		Action:      permission.Action,
		Name:        permission.Name,
		DisplayName: permission.DisplayName,
		Description: permission.Description,
		IsSystem:    permission.IsSystem,
		IsActive:    permission.IsActive,
		CreatedAt:   permission.CreatedAt,
		UpdatedAt:   permission.UpdatedAt,
	}
}

func toPermissionResponses(permissions []model.Permission) []param.PermissionResponse {
	responses := make([]param.PermissionResponse, 0, len(permissions))
	for i := range permissions {
		responses = append(responses, *toPermissionResponse(&permissions[i]))
	}

	return responses
}

func permissionName(service string, resource string, action string) string {
	return service + "." + resource + "." + action
}

func normalizeService(value string) string {
	value = normalizeKey(value)
	if value == "" {
		return "global"
	}

	return value
}

func normalizeOptionalKey(value string) string {
	if strings.TrimSpace(value) == "" {
		return ""
	}

	return normalizeKey(value)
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

func mapNotFound(message string, err error) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return serviceerror.NewNotFound(message, err)
	}

	return err
}
