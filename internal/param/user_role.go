package param

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"
)

type AssignRoleToUserRequest struct {
	UserID     uuid.UUID      `json:"user_id"`
	RoleID     uuid.UUID      `json:"role_id"`
	AssignedBy *uuid.UUID     `json:"assigned_by"`
	ExpiresAt  *time.Time     `json:"expires_at"`
	Metadata   datatypes.JSON `json:"metadata"`
}

type RemoveRoleFromUserRequest struct {
	UserID uuid.UUID `json:"user_id"`
	RoleID uuid.UUID `json:"role_id"`
}

type UserRoleResponse struct {
	ID         uuid.UUID      `json:"id"`
	UserID     uuid.UUID      `json:"user_id"`
	RoleID     uuid.UUID      `json:"role_id"`
	IsActive   bool           `json:"is_active"`
	AssignedBy *uuid.UUID     `json:"assigned_by,omitempty"`
	ExpiresAt  *time.Time     `json:"expires_at,omitempty"`
	Metadata   datatypes.JSON `json:"metadata"`
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
}
