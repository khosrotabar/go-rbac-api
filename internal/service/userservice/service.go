package userservice

import (
	"context"

	"github.com/google/uuid"
	"github.com/khosrotabar/go-rbac-api/internal/model"
	"github.com/khosrotabar/go-rbac-api/internal/param"
	"github.com/khosrotabar/go-rbac-api/internal/repository/psgsql/pgsqluser"
)

type Repository interface {
	Create(ctx context.Context, user *model.User) error
	GetByID(ctx context.Context, id uuid.UUID) (*model.User, error)
	GetByEmail(ctx context.Context, email string) (*model.User, error)
	GetByUsername(ctx context.Context, username string) (*model.User, error)
	GetByExternalSubject(ctx context.Context, identityProvider string, subject string) (*model.User, error)
	List(ctx context.Context, filter pgsqluser.UserFilter) ([]model.User, int64, error)
	Update(ctx context.Context, user *model.User) error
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
