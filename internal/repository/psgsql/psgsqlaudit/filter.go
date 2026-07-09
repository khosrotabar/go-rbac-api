package pgsqlaudit

import (
	"time"

	"github.com/google/uuid"
)

type AuditLogFilter struct {
	ActorUserID *uuid.UUID
	EventType   string
	TargetType  string
	TargetID    *uuid.UUID
	Service     string
	Resource    string
	Action      string
	Allowed     *bool
	RequestID   string
	TraceID     string
	CreatedFrom *time.Time
	CreatedTo   *time.Time
	Limit       int
	Offset      int
}
