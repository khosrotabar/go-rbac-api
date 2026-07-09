package rolepermissionservice

import (
	"context"

	"github.com/google/uuid"
	"github.com/khosrotabar/go-rbac-api/internal/model"
	"github.com/khosrotabar/go-rbac-api/internal/param"
)

type RolePermissionRepository interface {
	Create(ctx context.Context, rolePermission *model.RolePermission) error
	GetByID(ctx context.Context, id uuid.UUID) (*model.RolePermission, error)
	GetByRoleAndPermission(ctx context.Context, roleID uuid.UUID, permissionID uuid.UUID) (*model.RolePermission, error)
	ListByRoleID(ctx context.Context, roleID uuid.UUID) ([]model.RolePermission, error)
	ListByPermissionID(ctx context.Context, permissionID uuid.UUID) ([]model.RolePermission, error)
	DeleteByRoleAndPermission(ctx context.Context, roleID uuid.UUID, permissionID uuid.UUID) error
	Delete(ctx context.Context, id uuid.UUID) error
}

type RoleRepository interface {
	GetByID(ctx context.Context, id uuid.UUID) (*model.Role, error)
}

type PermissionRepository interface {
	GetByID(ctx context.Context, id uuid.UUID) (*model.Permission, error)
}

type AuditService interface {
	CreateFromContext(ctx context.Context, req param.CreateAuditLogRequest) error
}

type Service struct {
	rolePermissionRepo RolePermissionRepository
	roleRepo           RoleRepository
	permissionRepo     PermissionRepository
	auditService       AuditService
}

func New(rolePermissionRepo RolePermissionRepository, roleRepo RoleRepository, permissionRepo PermissionRepository, auditService AuditService) Service {
	return Service{
		rolePermissionRepo: rolePermissionRepo,
		roleRepo:           roleRepo,
		permissionRepo:     permissionRepo,
		auditService:       auditService,
	}
}
