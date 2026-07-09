package auditservice

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/khosrotabar/go-rbac-api/internal/auditctx"
	"github.com/khosrotabar/go-rbac-api/internal/model"
	"github.com/khosrotabar/go-rbac-api/internal/param"
	"github.com/khosrotabar/go-rbac-api/internal/repository/psgsql/psgsqlaudit"
	"github.com/khosrotabar/go-rbac-api/internal/service/serviceerror"
	"github.com/khosrotabar/go-rbac-api/pkg/logger"
	"go.opentelemetry.io/otel/trace"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

func (s Service) CreateFromContext(ctx context.Context, req param.CreateAuditLogRequest) error {
	actorMetadata := make(map[string]any)
	if actor, ok := auditctx.ActorFromContext(ctx); ok {
		if req.ActorUserID == nil && actor.UserID != nil {
			req.ActorUserID = actor.UserID
		}
		if req.RequestID == "" {
			req.RequestID = actor.RequestID
		}
		if req.TraceID == "" {
			req.TraceID = actor.TraceID
		}
		if req.SpanID == "" {
			req.SpanID = actor.SpanID
		}
		if req.IPAddress == "" {
			req.IPAddress = actor.IPAddress
		}
		if req.UserAgent == "" {
			req.UserAgent = actor.UserAgent
		}
		if actor.Type != "" {
			actorMetadata["actor_type"] = string(actor.Type)
		}
		if actor.Email != "" {
			actorMetadata["actor_email"] = actor.Email
		}
		if actor.Username != "" {
			actorMetadata["actor_username"] = actor.Username
		}
		if actor.ServiceClientID != nil {
			actorMetadata["service_client_id"] = actor.ServiceClientID.String()
		}
		if actor.ServiceClientName != "" {
			actorMetadata["service_client_name"] = actor.ServiceClientName
		}
	}

	if req.RequestID == "" {
		requestID := logger.RequestIDFromContext(ctx)
		if requestID != "-" {
			req.RequestID = requestID
		}
	}
	if req.TraceID == "" || req.SpanID == "" {
		spanContext := trace.SpanContextFromContext(ctx)
		if spanContext.IsValid() {
			if req.TraceID == "" {
				req.TraceID = spanContext.TraceID().String()
			}
			if req.SpanID == "" {
				req.SpanID = spanContext.SpanID().String()
			}
		}
	}
	req.Metadata = MergeMetadata(req.Metadata, actorMetadata)

	return s.CreateAuditLog(ctx, req)
}

func (s Service) CreateAuditLog(ctx context.Context, req param.CreateAuditLogRequest) error {
	// Request validation is handled before service layer by handlers using pkg/validator.
	log := &model.AuditLog{
		ActorUserID: req.ActorUserID,
		EventType:   req.EventType,
		TargetType:  req.TargetType,
		TargetID:    req.TargetID,
		Service:     req.Service,
		Resource:    req.Resource,
		Action:      req.Action,
		Allowed:     req.Allowed,
		Reason:      req.Reason,
		RequestID:   req.RequestID,
		TraceID:     req.TraceID,
		SpanID:      req.SpanID,
		IPAddress:   req.IPAddress,
		UserAgent:   req.UserAgent,
		Metadata:    sanitizeMetadataJSON(req.Metadata),
	}

	return s.repo.Create(ctx, log)
}

func (s Service) GetAuditLogByID(ctx context.Context, id uuid.UUID) (*param.AuditLogResponse, error) {
	log, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, mapNotFound("audit log not found", err)
	}

	return toAuditLogResponse(log), nil
}

func (s Service) ListAuditLogs(ctx context.Context, req param.ListAuditLogsRequest) (*param.ListAuditLogsResponse, error) {
	logs, total, err := s.repo.List(ctx, pgsqlaudit.AuditLogFilter{
		ActorUserID: req.ActorUserID,
		EventType:   req.EventType,
		TargetType:  req.TargetType,
		TargetID:    req.TargetID,
		Service:     req.Service,
		Resource:    req.Resource,
		Action:      req.Action,
		Allowed:     req.Allowed,
		RequestID:   req.RequestID,
		TraceID:     req.TraceID,
		CreatedFrom: req.CreatedFrom,
		CreatedTo:   req.CreatedTo,
		Limit:       req.Limit,
		Offset:      req.Offset,
	})
	if err != nil {
		return nil, err
	}

	return &param.ListAuditLogsResponse{
		Items:  toAuditLogResponses(logs),
		Total:  total,
		Limit:  req.Limit,
		Offset: req.Offset,
	}, nil
}

func toAuditLogResponse(log *model.AuditLog) *param.AuditLogResponse {
	return &param.AuditLogResponse{
		ID:          log.ID,
		ActorUserID: log.ActorUserID,
		EventType:   log.EventType,
		TargetType:  log.TargetType,
		TargetID:    log.TargetID,
		Service:     log.Service,
		Resource:    log.Resource,
		Action:      log.Action,
		Allowed:     log.Allowed,
		Reason:      log.Reason,
		RequestID:   log.RequestID,
		TraceID:     log.TraceID,
		SpanID:      log.SpanID,
		IPAddress:   log.IPAddress,
		UserAgent:   log.UserAgent,
		Metadata:    log.Metadata,
		CreatedAt:   log.CreatedAt,
	}
}

func toAuditLogResponses(logs []model.AuditLog) []param.AuditLogResponse {
	responses := make([]param.AuditLogResponse, 0, len(logs))
	for i := range logs {
		responses = append(responses, *toAuditLogResponse(&logs[i]))
	}

	return responses
}

func jsonDefault(value datatypes.JSON) datatypes.JSON {
	if len(value) == 0 {
		return datatypes.JSON([]byte("{}"))
	}

	return value
}

func mapNotFound(message string, err error) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return serviceerror.NewNotFound(message, err)
	}

	return err
}
