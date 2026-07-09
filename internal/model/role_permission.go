package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

type RolePermission struct {
	ID           uuid.UUID      `gorm:"column:id;type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	RoleID       uuid.UUID      `gorm:"column:role_id;type:uuid;not null" json:"role_id"`
	PermissionID uuid.UUID      `gorm:"column:permission_id;type:uuid;not null" json:"permission_id"`
	IsActive     bool           `gorm:"column:is_active;type:boolean;not null;default:true" json:"is_active"`
	GrantedBy    *uuid.UUID     `gorm:"column:granted_by;type:uuid" json:"granted_by,omitempty"`
	Metadata     datatypes.JSON `gorm:"column:metadata;type:jsonb;not null;default:'{}'::jsonb" json:"metadata"`
	CreatedAt    time.Time      `gorm:"column:created_at;type:timestamptz;not null;default:now()" json:"created_at"`
	UpdatedAt    time.Time      `gorm:"column:updated_at;type:timestamptz;not null;default:now()" json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"column:deleted_at;type:timestamptz;index" json:"deleted_at,omitempty"`
}

func (RolePermission) TableName() string {
	return "role_permissions"
}
