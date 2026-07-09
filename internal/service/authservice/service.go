package authservice

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/khosrotabar/go-rbac-api/internal/model"
	"github.com/khosrotabar/go-rbac-api/internal/param"
)

type UserRepository interface {
	GetByEmail(ctx context.Context, email string) (*model.User, error)
	GetByID(ctx context.Context, id uuid.UUID) (*model.User, error)
}

type SessionRepository interface {
	Create(ctx context.Context, session *model.AuthSession) error
	GetByID(ctx context.Context, id uuid.UUID) (*model.AuthSession, error)
	GetBySessionHash(ctx context.Context, sessionHash string) (*model.AuthSession, error)
	ListByUserID(ctx context.Context, userID uuid.UUID, limit int, offset int) ([]model.AuthSession, int64, error)
	UpdateLastUsedAt(ctx context.Context, id uuid.UUID, t time.Time) error
	Revoke(ctx context.Context, id uuid.UUID, revokedAt time.Time) error
	RevokeAllByUserID(ctx context.Context, userID uuid.UUID, revokedAt time.Time) error
	RevokeAllByUserIDExcept(ctx context.Context, userID uuid.UUID, exceptSessionID uuid.UUID, revokedAt time.Time) error
	Replace(ctx context.Context, oldSessionID uuid.UUID, newSessionID uuid.UUID, revokedAt time.Time) error
}

type AuditService interface {
	CreateFromContext(ctx context.Context, req param.CreateAuditLogRequest) error
}

type Service struct {
	userRepo        UserRepository
	sessionRepo     SessionRepository
	auditService    AuditService
	jwtSecret       string
	issuer          string
	accessTokenTTL  time.Duration
	refreshTokenTTL time.Duration
}

func New(
	userRepo UserRepository,
	sessionRepo SessionRepository,
	auditService AuditService,
	jwtSecret string,
	issuer string,
	accessTokenTTL time.Duration,
	refreshTokenTTL time.Duration,
) Service {
	return Service{
		userRepo:        userRepo,
		sessionRepo:     sessionRepo,
		auditService:    auditService,
		jwtSecret:       jwtSecret,
		issuer:          issuer,
		accessTokenTTL:  accessTokenTTL,
		refreshTokenTTL: refreshTokenTTL,
	}
}
