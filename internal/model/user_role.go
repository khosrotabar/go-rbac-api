package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

type UserRole struct {
	ID         uuid.UUID      `gorm:"column:id;type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	UserID     uuid.UUID      `gorm:"column:user_id;type:uuid;not null" json:"user_id"`
	RoleID     uuid.UUID      `gorm:"column:role_id;type:uuid;not null" json:"role_id"`
	IsActive   bool           `gorm:"column:is_active;type:boolean;not null;default:true" json:"is_active"`
	AssignedBy *uuid.UUID     `gorm:"column:assigned_by;type:uuid" json:"assigned_by,omitempty"`
	ExpiresAt  *time.Time     `gorm:"column:expires_at;type:timestamptz" json:"expires_at,omitempty"`
	Metadata   datatypes.JSON `gorm:"column:metadata;type:jsonb;not null;default:'{}'::jsonb" json:"metadata"`
	CreatedAt  time.Time      `gorm:"column:created_at;type:timestamptz;not null;default:now()" json:"created_at"`
	UpdatedAt  time.Time      `gorm:"column:updated_at;type:timestamptz;not null;default:now()" json:"updated_at"`
	DeletedAt  gorm.DeletedAt `gorm:"column:deleted_at;type:timestamptz;index" json:"deleted_at,omitempty"`
}

func (UserRole) TableName() string {
	return "user_roles"
}
