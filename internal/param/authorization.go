package param

import (
	"github.com/google/uuid"
	"gorm.io/datatypes"
)

type AuthorizeRequest struct {
	UserID           *uuid.UUID     `json:"user_id"`
	IdentityProvider string         `json:"identity_provider"`
	Subject          string         `json:"subject"`
	Service          string         `json:"service"`
	Resource         string         `json:"resource"`
	Action           string         `json:"action"`
	RequestID        string         `json:"request_id"`
	TraceID          string         `json:"trace_id"`
	SpanID           string         `json:"span_id"`
	IPAddress        string         `json:"ip_address"`
	UserAgent        string         `json:"user_agent"`
	Metadata         datatypes.JSON `json:"metadata"`
}

type AuthorizeResponse struct {
	Allowed             bool       `json:"allowed"`
	Reason              string     `json:"reason"`
	Permission          string     `json:"permission"`
	MatchedRoleID       *uuid.UUID `json:"matched_role_id,omitempty"`
	MatchedPermissionID *uuid.UUID `json:"matched_permission_id,omitempty"`
}
