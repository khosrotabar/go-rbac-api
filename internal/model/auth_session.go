package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

type AuthSession struct {
	ID                  uuid.UUID      `gorm:"column:id;type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	UserID              uuid.UUID      `gorm:"column:user_id;type:uuid;not null" json:"user_id"`
	SessionHash         string         `gorm:"column:session_hash;type:text;not null" json:"-"`
	AccessTokenHash     string         `gorm:"column:access_token_hash;type:text;not null" json:"-"`
	RefreshTokenHash    string         `gorm:"column:refresh_token_hash;type:text;not null" json:"-"`
	AccessJTI           string         `gorm:"column:access_jti;type:varchar(255);not null" json:"access_jti"`
	RefreshJTI          string         `gorm:"column:refresh_jti;type:varchar(255);not null" json:"refresh_jti"`
	AccessExpiresAt     time.Time      `gorm:"column:access_expires_at;type:timestamptz;not null" json:"access_expires_at"`
	RefreshExpiresAt    time.Time      `gorm:"column:refresh_expires_at;type:timestamptz;not null" json:"refresh_expires_at"`
	RevokedAt           *time.Time     `gorm:"column:revoked_at;type:timestamptz" json:"revoked_at,omitempty"`
	ReplacedBySessionID *uuid.UUID     `gorm:"column:replaced_by_session_id;type:uuid" json:"replaced_by_session_id,omitempty"`
	LastUsedAt          *time.Time     `gorm:"column:last_used_at;type:timestamptz" json:"last_used_at,omitempty"`
	IPAddress           string         `gorm:"column:ip_address;type:varchar(100)" json:"ip_address,omitempty"`
	UserAgent           string         `gorm:"column:user_agent;type:text" json:"user_agent,omitempty"`
	Metadata            datatypes.JSON `gorm:"column:metadata;type:jsonb;not null;default:'{}'" json:"metadata"`
	CreatedAt           time.Time      `gorm:"column:created_at;type:timestamptz;not null;default:now()" json:"created_at"`
	UpdatedAt           time.Time      `gorm:"column:updated_at;type:timestamptz;not null;default:now()" json:"updated_at"`
	DeletedAt           gorm.DeletedAt `gorm:"column:deleted_at;type:timestamptz;index" json:"deleted_at,omitempty"`
}

func (AuthSession) TableName() string {
	return "auth_sessions"
}
