package serviceclientservice

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/khosrotabar/go-rbac-api/internal/model"
	"github.com/khosrotabar/go-rbac-api/internal/param"
	"github.com/khosrotabar/go-rbac-api/internal/repository/psgsql/pgsqlserviceclient"
)

type Repository interface {
	Create(ctx context.Context, client *model.ServiceClient) error
	GetByID(ctx context.Context, id uuid.UUID) (*model.ServiceClient, error)
	GetByName(ctx context.Context, name string) (*model.ServiceClient, error)
	GetByKeyPrefix(ctx context.Context, prefix string) (*model.ServiceClient, error)
	List(ctx context.Context, filter pgsqlserviceclient.ServiceClientFilter) ([]model.ServiceClient, int64, error)
	Update(ctx context.Context, client *model.ServiceClient) error
	Delete(ctx context.Context, id uuid.UUID) error
	UpdateLastUsedAt(ctx context.Context, id uuid.UUID, t time.Time) error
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
