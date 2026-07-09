package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type User struct {
	ID               uuid.UUID      `gorm:"column:id;type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	Email            string         `gorm:"column:email;type:varchar(255);not null" json:"email"`
	Username         string         `gorm:"column:username;type:varchar(100)" json:"username,omitempty"`
	PasswordHash     *string        `gorm:"column:password_hash;type:text" json:"-"`
	IdentityProvider string         `gorm:"column:identity_provider;type:varchar(100);not null;default:local" json:"identity_provider"`
	ExternalSubject  *string        `gorm:"column:external_subject;type:varchar(255)" json:"external_subject,omitempty"`
	FirstName        string         `gorm:"column:first_name;type:varchar(100)" json:"first_name,omitempty"`
	LastName         string         `gorm:"column:last_name;type:varchar(100)" json:"last_name,omitempty"`
	IsActive         bool           `gorm:"column:is_active;type:boolean;not null;default:true" json:"is_active"`
	IsVerified       bool           `gorm:"column:is_verified;type:boolean;not null;default:false" json:"is_verified"`
	LastLoginAt      *time.Time     `gorm:"column:last_login_at;type:timestamptz" json:"last_login_at,omitempty"`
	CreatedAt        time.Time      `gorm:"column:created_at;type:timestamptz;not null;default:now()" json:"created_at"`
	UpdatedAt        time.Time      `gorm:"column:updated_at;type:timestamptz;not null;default:now()" json:"updated_at"`
	DeletedAt        gorm.DeletedAt `gorm:"column:deleted_at;type:timestamptz;index" json:"deleted_at,omitempty"`
}

func (User) TableName() string {
	return "users"
}
