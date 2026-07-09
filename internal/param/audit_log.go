package param

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"
)

type CreateAuditLogRequest struct {
	ActorUserID *uuid.UUID     `json:"actor_user_id"`
	EventType   string         `json:"event_type"`
	TargetType  string         `json:"target_type"`
	TargetID    *uuid.UUID     `json:"target_id"`
	Service     string         `json:"service"`
	Resource    string         `json:"resource"`
	Action      string         `json:"action"`
	Allowed     *bool          `json:"allowed"`
	Reason      string         `json:"reason"`
	RequestID   string         `json:"request_id"`
	TraceID     string         `json:"trace_id"`
	SpanID      string         `json:"span_id"`
	IPAddress   string         `json:"ip_address"`
	UserAgent   string         `json:"user_agent"`
	Metadata    datatypes.JSON `json:"metadata"`
}

type ListAuditLogsRequest struct {
	ActorUserID *uuid.UUID `json:"actor_user_id"`
	EventType   string     `json:"event_type"`
	TargetType  string     `json:"target_type"`
	TargetID    *uuid.UUID `json:"target_id"`
	Service     string     `json:"service"`
	Resource    string     `json:"resource"`
	Action      string     `json:"action"`
	Allowed     *bool      `json:"allowed"`
	RequestID   string     `json:"request_id"`
	TraceID     string     `json:"trace_id"`
	CreatedFrom *time.Time `json:"created_from"`
	CreatedTo   *time.Time `json:"created_to"`
	Limit       int        `json:"limit"`
	Offset      int        `json:"offset"`
}

type AuditLogResponse struct {
	ID          uuid.UUID      `json:"id"`
	ActorUserID *uuid.UUID     `json:"actor_user_id,omitempty"`
	EventType   string         `json:"event_type"`
	TargetType  string         `json:"target_type"`
	TargetID    *uuid.UUID     `json:"target_id,omitempty"`
	Service     string         `json:"service"`
	Resource    string         `json:"resource"`
	Action      string         `json:"action"`
	Allowed     *bool          `json:"allowed,omitempty"`
	Reason      string         `json:"reason"`
	RequestID   string         `json:"request_id"`
	TraceID     string         `json:"trace_id"`
	SpanID      string         `json:"span_id"`
	IPAddress   string         `json:"ip_address"`
	UserAgent   string         `json:"user_agent"`
	Metadata    datatypes.JSON `json:"metadata"`
	CreatedAt   time.Time      `json:"created_at"`
}

type ListAuditLogsResponse struct {
	Items  []AuditLogResponse `json:"items"`
	Total  int64              `json:"total"`
	Limit  int                `json:"limit"`
	Offset int                `json:"offset"`
}
