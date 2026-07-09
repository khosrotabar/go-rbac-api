package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Permission struct {
	ID          uuid.UUID      `gorm:"column:id;type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	Service     string         `gorm:"column:service;type:varchar(100);not null;default:global" json:"service"`
	Resource    string         `gorm:"column:resource;type:varchar(100);not null" json:"resource"`
	Action      string         `gorm:"column:action;type:varchar(100);not null" json:"action"`
	Name        string         `gorm:"column:name;type:varchar(255);not null" json:"name"`
	DisplayName string         `gorm:"column:display_name;type:varchar(150)" json:"display_name,omitempty"`
	Description string         `gorm:"column:description;type:text" json:"description,omitempty"`
	IsSystem    bool           `gorm:"column:is_system;type:boolean;not null;default:false" json:"is_system"`
	IsActive    bool           `gorm:"column:is_active;type:boolean;not null;default:true" json:"is_active"`
	CreatedAt   time.Time      `gorm:"column:created_at;type:timestamptz;not null;default:now()" json:"created_at"`
	UpdatedAt   time.Time      `gorm:"column:updated_at;type:timestamptz;not null;default:now()" json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"column:deleted_at;type:timestamptz;index" json:"deleted_at,omitempty"`
}

func (Permission) TableName() string {
	return "permissions"
}
