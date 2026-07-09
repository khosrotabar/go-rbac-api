package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

type ServiceClient struct {
	ID          uuid.UUID      `gorm:"column:id;type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	Name        string         `gorm:"column:name;type:varchar(100);not null" json:"name"`
	DisplayName string         `gorm:"column:display_name;type:varchar(150)" json:"display_name,omitempty"`
	Description string         `gorm:"column:description;type:text" json:"description,omitempty"`
	KeyPrefix   string         `gorm:"column:key_prefix;type:varchar(32);not null" json:"key_prefix"`
	KeyHash     string         `gorm:"column:key_hash;type:text;not null" json:"-"`
	IsActive    bool           `gorm:"column:is_active;type:boolean;not null;default:true" json:"is_active"`
	LastUsedAt  *time.Time     `gorm:"column:last_used_at;type:timestamptz" json:"last_used_at,omitempty"`
	Metadata    datatypes.JSON `gorm:"column:metadata;type:jsonb;not null;default:'{}'" json:"metadata"`
	CreatedAt   time.Time      `gorm:"column:created_at;type:timestamptz;not null;default:now()" json:"created_at"`
	UpdatedAt   time.Time      `gorm:"column:updated_at;type:timestamptz;not null;default:now()" json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"column:deleted_at;type:timestamptz;index" json:"deleted_at,omitempty"`
}

func (ServiceClient) TableName() string {
	return "service_clients"
}
