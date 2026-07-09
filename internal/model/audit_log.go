package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"
)

type AuditLog struct {
	ID          uuid.UUID      `gorm:"column:id;type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	ActorUserID *uuid.UUID     `gorm:"column:actor_user_id;type:uuid" json:"actor_user_id,omitempty"`
	EventType   string         `gorm:"column:event_type;type:varchar(100);not null" json:"event_type"`
	TargetType  string         `gorm:"column:target_type;type:varchar(100)" json:"target_type,omitempty"`
	TargetID    *uuid.UUID     `gorm:"column:target_id;type:uuid" json:"target_id,omitempty"`
	Service     string         `gorm:"column:service;type:varchar(100)" json:"service,omitempty"`
	Resource    string         `gorm:"column:resource;type:varchar(100)" json:"resource,omitempty"`
	Action      string         `gorm:"column:action;type:varchar(100)" json:"action,omitempty"`
	Allowed     *bool          `gorm:"column:allowed;type:boolean" json:"allowed,omitempty"`
	Reason      string         `gorm:"column:reason;type:text" json:"reason,omitempty"`
	RequestID   string         `gorm:"column:request_id;type:varchar(100)" json:"request_id,omitempty"`
	TraceID     string         `gorm:"column:trace_id;type:varchar(100)" json:"trace_id,omitempty"`
	SpanID      string         `gorm:"column:span_id;type:varchar(100)" json:"span_id,omitempty"`
	IPAddress   string         `gorm:"column:ip_address;type:varchar(100)" json:"ip_address,omitempty"`
	UserAgent   string         `gorm:"column:user_agent;type:text" json:"user_agent,omitempty"`
	Metadata    datatypes.JSON `gorm:"column:metadata;type:jsonb;not null;default:'{}'::jsonb" json:"metadata"`
	CreatedAt   time.Time      `gorm:"column:created_at;type:timestamptz;not null;default:now()" json:"created_at"`
}

func (AuditLog) TableName() string {
	return "audit_logs"
}
