package permissionservice

import (
	"context"

	"github.com/google/uuid"
	"github.com/khosrotabar/go-rbac-api/internal/model"
	"github.com/khosrotabar/go-rbac-api/internal/param"
	"github.com/khosrotabar/go-rbac-api/internal/repository/psgsql/pgsqlpermission"
)

type Repository interface {
	Create(ctx context.Context, permission *model.Permission) error
	GetByID(ctx context.Context, id uuid.UUID) (*model.Permission, error)
	GetByName(ctx context.Context, name string) (*model.Permission, error)
	GetByParts(ctx context.Context, service string, resource string, action string) (*model.Permission, error)
	List(ctx context.Context, filter pgsqlpermission.PermissionFilter) ([]model.Permission, int64, error)
	Update(ctx context.Context, permission *model.Permission) error
	Delete(ctx context.Context, id uuid.UUID) error
}

type AuditService interface {
	CreateFromContext(ctx context.Context, req param.CreateAuditLogRequest) error
}

type Service struct {
	repo         Repository
	auditService AuditService
}

func New(repo Repository, auditService AuditService) Service {
	return Service{repo: repo, auditService: auditService}
}
