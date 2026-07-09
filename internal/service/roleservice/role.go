package roleservice

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"
	"github.com/khosrotabar/go-rbac-api/internal/model"
	"github.com/khosrotabar/go-rbac-api/internal/param"
	"github.com/khosrotabar/go-rbac-api/internal/repository/psgsql/pgsqlrole"
	"github.com/khosrotabar/go-rbac-api/internal/service/auditservice"
	"github.com/khosrotabar/go-rbac-api/internal/service/serviceerror"
	"gorm.io/gorm"
)

func (s Service) CreateRole(ctx context.Context, req param.CreateRoleRequest) (*param.RoleResponse, error) {
	// Request validation is handled before service layer by handlers using pkg/validator.
	role := &model.Role{
		Service:     normalizeService(req.Service),
		Name:        normalizeKey(req.Name),
		DisplayName: strings.TrimSpace(req.DisplayName),
		Description: strings.TrimSpace(req.Description),
		IsSystem:    req.IsSystem,
		IsActive:    boolDefault(req.IsActive, true),
	}

	if err := s.repo.Create(ctx, role); err != nil {
		return nil, err
	}
	s.audit(ctx, param.CreateAuditLogRequest{
		EventType:  "role.created",
		TargetType: "role",
		TargetID:   &role.ID,
		Service:    role.Service,
		Resource:   "roles",
		Action:     "create",
		Reason:     "role created",
		Metadata: auditservice.SafeMetadata(map[string]any{
			"name":         role.Name,
			"display_name": role.DisplayName,
			"is_system":    role.IsSystem,
		}),
	})

	return toRoleResponse(role), nil
}

func (s Service) GetRoleByID(ctx context.Context, id uuid.UUID) (*param.RoleResponse, error) {
	role, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, mapNotFound("role not found", err)
	}

	return toRoleResponse(role), nil
}

func (s Service) GetRoleByName(ctx context.Context, service string, name string) (*param.RoleResponse, error) {
	role, err := s.repo.GetByName(ctx, normalizeService(service), normalizeKey(name))
	if err != nil {
		return nil, mapNotFound("role not found", err)
	}

	return toRoleResponse(role), nil
}

func (s Service) ListRoles(ctx context.Context, req param.ListRolesRequest) (*param.ListRolesResponse, error) {
	roles, total, err := s.repo.List(ctx, pgsqlrole.RoleFilter{
		Search:   req.Search,
		Service:  normalizeOptionalKey(req.Service),
		IsActive: req.IsActive,
		IsSystem: req.IsSystem,
		Limit:    req.Limit,
		Offset:   req.Offset,
	})
	if err != nil {
		return nil, err
	}

	return &param.ListRolesResponse{
		Items:  toRoleResponses(roles),
		Total:  total,
		Limit:  req.Limit,
		Offset: req.Offset,
	}, nil
}

func (s Service) UpdateRole(ctx context.Context, id uuid.UUID, req param.UpdateRoleRequest) (*param.RoleResponse, error) {
	role, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, mapNotFound("role not found", err)
	}

	if req.DisplayName != nil {
		role.DisplayName = strings.TrimSpace(*req.DisplayName)
	}
	if req.Description != nil {
		role.Description = strings.TrimSpace(*req.Description)
	}
	if req.IsActive != nil {
		role.IsActive = *req.IsActive
	}

	if err := s.repo.Update(ctx, role); err != nil {
		return nil, err
	}
	s.audit(ctx, param.CreateAuditLogRequest{
		EventType:  "role.updated",
		TargetType: "role",
		TargetID:   &role.ID,
		Service:    role.Service,
		Resource:   "roles",
		Action:     "update",
		Reason:     "role updated",
		Metadata: auditservice.SafeMetadata(map[string]any{
			"name":         role.Name,
			"display_name": role.DisplayName,
			"is_active":    role.IsActive,
		}),
	})

	return toRoleResponse(role), nil
}

func (s Service) DeleteRole(ctx context.Context, id uuid.UUID) error {
	role, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return mapNotFound("role not found", err)
	}
	if role.IsSystem {
		return serviceerror.NewSystemProtected("system role cannot be deleted", nil)
	}

	if err := s.repo.Delete(ctx, id); err != nil {
		return err
	}
	s.audit(ctx, param.CreateAuditLogRequest{
		EventType:  "role.deleted",
		TargetType: "role",
		TargetID:   &id,
		Service:    role.Service,
		Resource:   "roles",
		Action:     "delete",
		Reason:     "role deleted",
		Metadata: auditservice.SafeMetadata(map[string]any{
			"name": role.Name,
		}),
	})

	return nil
}

func toRoleResponse(role *model.Role) *param.RoleResponse {
	return &param.RoleResponse{
		ID:          role.ID,
		Service:     role.Service,
		Name:        role.Name,
		DisplayName: role.DisplayName,
		Description: role.Description,
		IsSystem:    role.IsSystem,
		IsActive:    role.IsActive,
		CreatedAt:   role.CreatedAt,
		UpdatedAt:   role.UpdatedAt,
	}
}

func toRoleResponses(roles []model.Role) []param.RoleResponse {
	responses := make([]param.RoleResponse, 0, len(roles))
	for i := range roles {
		responses = append(responses, *toRoleResponse(&roles[i]))
	}

	return responses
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
