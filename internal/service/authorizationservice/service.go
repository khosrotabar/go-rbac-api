package authorizationservice

import (
	"context"

	"github.com/google/uuid"
	"github.com/khosrotabar/go-rbac-api/internal/model"
	"github.com/khosrotabar/go-rbac-api/internal/param"
)

type UserRepository interface {
	GetByID(ctx context.Context, id uuid.UUID) (*model.User, error)
	GetByExternalSubject(ctx context.Context, identityProvider string, subject string) (*model.User, error)
}

type UserRoleRepository interface {
	ListByUserID(ctx context.Context, userID uuid.UUID) ([]model.UserRole, error)
}

type RoleRepository interface {
	GetByID(ctx context.Context, id uuid.UUID) (*model.Role, error)
}

type RolePermissionRepository interface {
	ListByRoleID(ctx context.Context, roleID uuid.UUID) ([]model.RolePermission, error)
}

type PermissionRepository interface {
	GetByID(ctx context.Context, id uuid.UUID) (*model.Permission, error)
	GetByParts(ctx context.Context, service string, resource string, action string) (*model.Permission, error)
}

type AuditService interface {
	CreateAuditLog(ctx context.Context, req param.CreateAuditLogRequest) error
	CreateFromContext(ctx context.Context, req param.CreateAuditLogRequest) error
}

type Service struct {
	userRepo           UserRepository
	userRoleRepo       UserRoleRepository
	roleRepo           RoleRepository
	rolePermissionRepo RolePermissionRepository
	permissionRepo     PermissionRepository
	auditService       AuditService
}

func New(
	userRepo UserRepository,
	userRoleRepo UserRoleRepository,
	roleRepo RoleRepository,
	rolePermissionRepo RolePermissionRepository,
	permissionRepo PermissionRepository,
	auditService AuditService,
) Service {
	return Service{
		userRepo:           userRepo,
		userRoleRepo:       userRoleRepo,
		roleRepo:           roleRepo,
		rolePermissionRepo: rolePermissionRepo,
		permissionRepo:     permissionRepo,
		auditService:       auditService,
	}
}
