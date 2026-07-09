package authorizationservice

import (
	"context"
	"encoding/json"
	"errors"
	"strings"

	"github.com/google/uuid"
	"github.com/khosrotabar/go-rbac-api/internal/model"
	"github.com/khosrotabar/go-rbac-api/internal/param"
	"github.com/khosrotabar/go-rbac-api/pkg/logger"
	"go.uber.org/zap"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

var errInvalidAuthorizationRequest = errors.New("invalid authorization request")

func (s Service) Authorize(ctx context.Context, req param.AuthorizeRequest) (*param.AuthorizeResponse, error) {
	// Request validation is handled before service layer by handlers using pkg/validator.
	service := normalizeService(req.Service)
	resource := normalizeKey(req.Resource)
	action := normalizeKey(req.Action)
	permissionLabel := permissionName(service, resource, action)

	if service == "" || resource == "" || action == "" {
		response := deny("invalid authorization request", permissionLabel)
		s.writeAudit(ctx, req, nil, response, service, resource, action)
		return response, nil
	}

	user, err := s.resolveUser(ctx, req)
	if err != nil {
		if errors.Is(err, errInvalidAuthorizationRequest) {
			response := deny("invalid authorization request", permissionLabel)
			s.writeAudit(ctx, req, nil, response, service, resource, action)
			return response, nil
		}
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response := deny("user not found", permissionLabel)
			s.writeAudit(ctx, req, nil, response, service, resource, action)
			return response, nil
		}
		return nil, err
	}
	if !user.IsActive {
		response := deny("user is inactive", permissionLabel)
		s.writeAudit(ctx, req, &user.ID, response, service, resource, action)
		return response, nil
	}

	permission, err := s.permissionRepo.GetByParts(ctx, service, resource, action)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response := deny("permission not found", permissionLabel)
			s.writeAudit(ctx, req, &user.ID, response, service, resource, action)
			return response, nil
		}
		return nil, err
	}
	if !permission.IsActive {
		response := deny("permission is inactive", permissionLabel)
		s.writeAudit(ctx, req, &user.ID, response, service, resource, action)
		return response, nil
	}

	userRoles, err := s.userRoleRepo.ListByUserID(ctx, user.ID)
	if err != nil {
		return nil, err
	}

	for i := range userRoles {
		userRole := userRoles[i]

		role, err := s.roleRepo.GetByID(ctx, userRole.RoleID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				continue
			}
			return nil, err
		}
		if !role.IsActive {
			continue
		}

		rolePermissions, err := s.rolePermissionRepo.ListByRoleID(ctx, role.ID)
		if err != nil {
			return nil, err
		}

		for j := range rolePermissions {
			rolePermission := rolePermissions[j]
			if rolePermission.PermissionID != permission.ID {
				continue
			}

			permissionFromRole, err := s.permissionRepo.GetByID(ctx, rolePermission.PermissionID)
			if err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					continue
				}
				return nil, err
			}
			if !permissionFromRole.IsActive {
				continue
			}

			response := &param.AuthorizeResponse{
				Allowed:             true,
				Reason:              "permission granted through role",
				Permission:          permissionLabel,
				MatchedRoleID:       &role.ID,
				MatchedPermissionID: &permissionFromRole.ID,
			}
			s.writeAudit(ctx, req, &user.ID, response, service, resource, action)
			return response, nil
		}
	}

	response := deny("missing permission", permissionLabel)
	s.writeAudit(ctx, req, &user.ID, response, service, resource, action)
	return response, nil
}

func (s Service) resolveUser(ctx context.Context, req param.AuthorizeRequest) (*model.User, error) {
	if req.UserID != nil && *req.UserID != uuid.Nil {
		return s.userRepo.GetByID(ctx, *req.UserID)
	}

	identityProvider := normalizeIdentityProvider(req.IdentityProvider)
	subject := strings.TrimSpace(req.Subject)
	if identityProvider == "" || subject == "" {
		return nil, errInvalidAuthorizationRequest
	}

	return s.userRepo.GetByExternalSubject(ctx, identityProvider, subject)
}

func (s Service) writeAudit(ctx context.Context, req param.AuthorizeRequest, actorUserID *uuid.UUID, response *param.AuthorizeResponse, service string, resource string, action string) {
	if s.auditService == nil {
		return
	}

	if err := s.auditService.CreateFromContext(ctx, param.CreateAuditLogRequest{
		ActorUserID: actorUserID,
		EventType:   "authorization.decision",
		TargetType:  "permission",
		TargetID:    response.MatchedPermissionID,
		Service:     service,
		Resource:    resource,
		Action:      action,
		Allowed:     &response.Allowed,
		Reason:      response.Reason,
		RequestID:   req.RequestID,
		TraceID:     req.TraceID,
		SpanID:      req.SpanID,
		IPAddress:   req.IPAddress,
		UserAgent:   req.UserAgent,
		Metadata:    authorizationMetadata(req),
	}); err != nil {
		logger.LoggerWithContext(ctx).Error("failed to write authorization audit log", zap.Error(err))
	}
}

func deny(reason string, permission string) *param.AuthorizeResponse {
	return &param.AuthorizeResponse{
		Allowed:    false,
		Reason:     reason,
		Permission: permission,
	}
}

func permissionName(service string, resource string, action string) string {
	return service + "." + resource + "." + action
}

func normalizeService(value string) string {
	value = normalizeKey(value)
	if value == "" {
		return "global"
	}

	return value
}

func normalizeIdentityProvider(value string) string {
	value = normalizeKey(value)
	if value == "" {
		return "local"
	}

	return value
}

func normalizeKey(value string) string {
	return strings.ToLower(strings.TrimSpace(value))
}

func authorizationMetadata(req param.AuthorizeRequest) datatypes.JSON {
	metadata := make(map[string]any)
	if len(req.Metadata) > 0 {
		if err := json.Unmarshal(req.Metadata, &metadata); err != nil {
			if json.Valid(req.Metadata) {
				metadata["request_metadata"] = json.RawMessage(req.Metadata)
			} else {
				metadata["request_metadata"] = string(req.Metadata)
			}
		}
	}
	if req.IdentityProvider != "" {
		metadata["identity_provider"] = normalizeIdentityProvider(req.IdentityProvider)
	}
	if strings.TrimSpace(req.Subject) != "" {
		metadata["subject"] = strings.TrimSpace(req.Subject)
	}
	if len(metadata) == 0 {
		return jsonDefault(nil)
	}

	value, err := json.Marshal(metadata)
	if err != nil {
		return jsonDefault(req.Metadata)
	}

	return datatypes.JSON(value)
}

func jsonDefault(value datatypes.JSON) datatypes.JSON {
	if len(value) == 0 {
		return datatypes.JSON([]byte("{}"))
	}

	return value
}
