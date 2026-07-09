package serviceclientservice

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/khosrotabar/go-rbac-api/internal/model"
	"github.com/khosrotabar/go-rbac-api/internal/param"
	"github.com/khosrotabar/go-rbac-api/internal/repository/psgsql/pgsqlserviceclient"
	"github.com/khosrotabar/go-rbac-api/internal/service/auditservice"
	"github.com/khosrotabar/go-rbac-api/internal/service/serviceerror"
	"github.com/khosrotabar/go-rbac-api/pkg/apikey"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

var emptyMetadata = datatypes.JSON([]byte("{}"))

func (s Service) CreateServiceClient(ctx context.Context, req param.CreateServiceClientRequest) (*param.CreateServiceClientResponse, error) {
	req.Name = normalizeKey(req.Name)
	req.DisplayName = strings.TrimSpace(req.DisplayName)
	req.Description = strings.TrimSpace(req.Description)

	if req.Name == "" {
		return nil, serviceerror.NewValidation("name is required", nil)
	}
	if _, err := s.repo.GetByName(ctx, req.Name); err == nil {
		return nil, serviceerror.NewConflict("service client already exists", nil)
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	plainKey, prefix, hash, err := apikey.Generate()
	if err != nil {
		return nil, err
	}

	client := &model.ServiceClient{
		Name:        req.Name,
		DisplayName: req.DisplayName,
		Description: req.Description,
		KeyPrefix:   prefix,
		KeyHash:     hash,
		IsActive:    boolDefault(req.IsActive, true),
		Metadata:    jsonDefault(req.Metadata),
	}
	if err := s.repo.Create(ctx, client); err != nil {
		return nil, err
	}
	s.audit(ctx, param.CreateAuditLogRequest{
		EventType:  "service_client.created",
		TargetType: "service_client",
		TargetID:   &client.ID,
		Service:    "rbac",
		Resource:   "service_clients",
		Action:     "create",
		Reason:     "service client created",
		Metadata: auditservice.SafeMetadata(map[string]any{
			"name":       client.Name,
			"key_prefix": client.KeyPrefix,
			"is_active":  client.IsActive,
		}),
	})

	return &param.CreateServiceClientResponse{
		Client: toServiceClientResponse(client),
		APIKey: plainKey,
	}, nil
}

func (s Service) GetServiceClientByID(ctx context.Context, id uuid.UUID) (*param.ServiceClientResponse, error) {
	client, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, mapNotFound("service client not found", err)
	}

	response := toServiceClientResponse(client)
	return &response, nil
}

func (s Service) ListServiceClients(ctx context.Context, req param.ListServiceClientsRequest) (*param.ListServiceClientsResponse, error) {
	clients, total, err := s.repo.List(ctx, pgsqlserviceclient.ServiceClientFilter{
		Search:   req.Search,
		IsActive: req.IsActive,
		Limit:    req.Limit,
		Offset:   req.Offset,
	})
	if err != nil {
		return nil, err
	}

	return &param.ListServiceClientsResponse{
		Items:  toServiceClientResponses(clients),
		Total:  total,
		Limit:  req.Limit,
		Offset: req.Offset,
	}, nil
}

func (s Service) DeleteServiceClient(ctx context.Context, id uuid.UUID) error {
	client, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return mapNotFound("service client not found", err)
	}

	if err := s.repo.Delete(ctx, id); err != nil {
		return err
	}
	s.audit(ctx, param.CreateAuditLogRequest{
		EventType:  "service_client.deleted",
		TargetType: "service_client",
		TargetID:   &id,
		Service:    "rbac",
		Resource:   "service_clients",
		Action:     "delete",
		Reason:     "service client deleted",
		Metadata: auditservice.SafeMetadata(map[string]any{
			"name":       client.Name,
			"key_prefix": client.KeyPrefix,
		}),
	})

	return nil
}

func (s Service) Authenticate(ctx context.Context, serviceName string, plainKey string) (*param.AuthenticatedServiceClient, error) {
	serviceName = normalizeKey(serviceName)
	plainKey = strings.TrimSpace(plainKey)
	if serviceName == "" || plainKey == "" {
		s.auditServiceClientAuth(ctx, nil, serviceName, "", false, "missing service credentials")
		return nil, serviceerror.NewValidation("invalid service credentials", nil)
	}

	prefix, err := apikey.Prefix(plainKey)
	if err != nil {
		s.auditServiceClientAuth(ctx, nil, serviceName, "", false, "invalid key prefix")
		return nil, serviceerror.NewForbidden("invalid service credentials", nil)
	}

	client, err := s.repo.GetByKeyPrefix(ctx, prefix)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			s.auditServiceClientAuth(ctx, nil, serviceName, prefix, false, "service client not found")
			return nil, serviceerror.NewForbidden("invalid service credentials", nil)
		}
		return nil, err
	}
	if client.Name != serviceName {
		s.auditServiceClientAuth(ctx, client, serviceName, prefix, false, "service name mismatch")
		return nil, serviceerror.NewForbidden("invalid service credentials", nil)
	}
	if !client.IsActive {
		s.auditServiceClientAuth(ctx, client, serviceName, prefix, false, "service client is inactive")
		return nil, serviceerror.NewForbidden("invalid service credentials", nil)
	}
	if !apikey.Validate(plainKey, client.KeyHash) {
		s.auditServiceClientAuth(ctx, client, serviceName, prefix, false, "invalid service key")
		return nil, serviceerror.NewForbidden("invalid service credentials", nil)
	}

	now := time.Now()
	if err := s.repo.UpdateLastUsedAt(ctx, client.ID, now); err != nil {
		return nil, err
	}
	s.auditServiceClientAuth(ctx, client, serviceName, prefix, true, "service client authenticated")

	return &param.AuthenticatedServiceClient{
		ID:       client.ID,
		Name:     client.Name,
		IsActive: client.IsActive,
	}, nil
}

func toServiceClientResponse(client *model.ServiceClient) param.ServiceClientResponse {
	return param.ServiceClientResponse{
		ID:          client.ID,
		Name:        client.Name,
		DisplayName: client.DisplayName,
		Description: client.Description,
		KeyPrefix:   client.KeyPrefix,
		IsActive:    client.IsActive,
		LastUsedAt:  client.LastUsedAt,
		Metadata:    jsonDefault(client.Metadata),
		CreatedAt:   client.CreatedAt,
		UpdatedAt:   client.UpdatedAt,
	}
}

func toServiceClientResponses(clients []model.ServiceClient) []param.ServiceClientResponse {
	responses := make([]param.ServiceClientResponse, 0, len(clients))
	for i := range clients {
		responses = append(responses, toServiceClientResponse(&clients[i]))
	}

	return responses
}

func normalizeKey(value string) string {
	return strings.ToLower(strings.TrimSpace(value))
}

func boolDefault(value *bool, fallback bool) bool {
	if value == nil {
		return fallback
	}

	return *value
}

func jsonDefault(value datatypes.JSON) datatypes.JSON {
	if len(value) == 0 {
		return emptyMetadata
	}

	return value
}

func mapNotFound(message string, err error) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return serviceerror.NewNotFound(message, err)
	}

	return err
}

func (s Service) auditServiceClientAuth(ctx context.Context, client *model.ServiceClient, serviceName string, keyPrefix string, allowed bool, reason string) {
	eventType := "service_client.auth.failed"
	var targetID *uuid.UUID
	if allowed {
		eventType = "service_client.auth.success"
	}
	if client != nil {
		targetID = &client.ID
		if serviceName == "" {
			serviceName = client.Name
		}
		if keyPrefix == "" {
			keyPrefix = client.KeyPrefix
		}
	}

	s.audit(ctx, param.CreateAuditLogRequest{
		EventType:  eventType,
		TargetType: "service_client",
		TargetID:   targetID,
		Service:    "rbac",
		Resource:   "service_clients",
		Action:     "authenticate",
		Allowed:    &allowed,
		Reason:     reason,
		Metadata: auditservice.SafeMetadata(map[string]any{
			"service_name": serviceName,
			"key_prefix":   keyPrefix,
		}),
	})
}
