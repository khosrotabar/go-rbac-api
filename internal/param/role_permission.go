package param

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"
)

type AssignPermissionToRoleRequest struct {
	RoleID       uuid.UUID      `json:"role_id"`
	PermissionID uuid.UUID      `json:"permission_id"`
	GrantedBy    *uuid.UUID     `json:"granted_by"`
	Metadata     datatypes.JSON `json:"metadata"`
}

type RemovePermissionFromRoleRequest struct {
	RoleID       uuid.UUID `json:"role_id"`
	PermissionID uuid.UUID `json:"permission_id"`
}

type RolePermissionResponse struct {
	ID           uuid.UUID      `json:"id"`
	RoleID       uuid.UUID      `json:"role_id"`
	PermissionID uuid.UUID      `json:"permission_id"`
	IsActive     bool           `json:"is_active"`
	GrantedBy    *uuid.UUID     `json:"granted_by,omitempty"`
	Metadata     datatypes.JSON `json:"metadata"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
}
