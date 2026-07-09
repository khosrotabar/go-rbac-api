package userroleservice

import (
	"context"

	"github.com/google/uuid"
	"github.com/khosrotabar/go-rbac-api/internal/model"
	"github.com/khosrotabar/go-rbac-api/internal/param"
)

type UserRoleRepository interface {
	Create(ctx context.Context, userRole *model.UserRole) error
	GetByID(ctx context.Context, id uuid.UUID) (*model.UserRole, error)
	GetByUserAndRole(ctx context.Context, userID uuid.UUID, roleID uuid.UUID) (*model.UserRole, error)
	ListByUserID(ctx context.Context, userID uuid.UUID) ([]model.UserRole, error)
	ListByRoleID(ctx context.Context, roleID uuid.UUID) ([]model.UserRole, error)
	DeleteByUserAndRole(ctx context.Context, userID uuid.UUID, roleID uuid.UUID) error
	Delete(ctx context.Context, id uuid.UUID) error
}

type UserRepository interface {
	GetByID(ctx context.Context, id uuid.UUID) (*model.User, error)
}

type RoleRepository interface {
	GetByID(ctx context.Context, id uuid.UUID) (*model.Role, error)
}

type AuditService interface {
	CreateFromContext(ctx context.Context, req param.CreateAuditLogRequest) error
}

type Service struct {
	userRoleRepo UserRoleRepository
	userRepo     UserRepository
	roleRepo     RoleRepository
	auditService AuditService
}

func New(userRoleRepo UserRoleRepository, userRepo UserRepository, roleRepo RoleRepository, auditService AuditService) Service {
	return Service{
		userRoleRepo: userRoleRepo,
		userRepo:     userRepo,
		roleRepo:     roleRepo,
		auditService: auditService,
	}
}
