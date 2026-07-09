package roleservice

import (
	"context"

	"github.com/google/uuid"
	"github.com/khosrotabar/go-rbac-api/internal/model"
	"github.com/khosrotabar/go-rbac-api/internal/param"
	"github.com/khosrotabar/go-rbac-api/internal/repository/psgsql/pgsqlrole"
)

type Repository interface {
	Create(ctx context.Context, role *model.Role) error
	GetByID(ctx context.Context, id uuid.UUID) (*model.Role, error)
	GetByName(ctx context.Context, service string, name string) (*model.Role, error)
	List(ctx context.Context, filter pgsqlrole.RoleFilter) ([]model.Role, int64, error)
	Update(ctx context.Context, role *model.Role) error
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
