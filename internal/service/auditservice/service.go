package auditservice

import (
	"context"

	"github.com/google/uuid"
	"github.com/khosrotabar/go-rbac-api/internal/model"
	"github.com/khosrotabar/go-rbac-api/internal/repository/psgsql/psgsqlaudit"
)

type Repository interface {
	Create(ctx context.Context, log *model.AuditLog) error
	GetByID(ctx context.Context, id uuid.UUID) (*model.AuditLog, error)
	List(ctx context.Context, filter pgsqlaudit.AuditLogFilter) ([]model.AuditLog, int64, error)
}

type Service struct {
	repo Repository
}

func New(repo Repository) Service {
	return Service{repo: repo}
}
