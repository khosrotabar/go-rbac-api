package rolepermissionservice

import (
	"context"

	"github.com/khosrotabar/go-rbac-api/internal/param"
	"github.com/khosrotabar/go-rbac-api/pkg/logger"
	"go.uber.org/zap"
)

func (s Service) audit(ctx context.Context, req param.CreateAuditLogRequest) {
	if s.auditService == nil {
		return
	}
	if err := s.auditService.CreateFromContext(ctx, req); err != nil {
		logger.LoggerWithContext(ctx).Warn("failed to write audit log", zap.String("event_type", req.EventType), zap.Error(err))
	}
}
