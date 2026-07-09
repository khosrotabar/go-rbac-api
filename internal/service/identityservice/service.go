package identityservice

import (
	"context"

	"github.com/khosrotabar/go-rbac-api/internal/model"
	"github.com/khosrotabar/go-rbac-api/internal/param"
)

type Repository interface {
	GetByExternalSubject(ctx context.Context, identityProvider string, subject string) (*model.User, error)
	GetByEmail(ctx context.Context, email string) (*model.User, error)
	Create(ctx context.Context, user *model.User) error
	Update(ctx context.Context, user *model.User) error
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
