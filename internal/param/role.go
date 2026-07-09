package param

import (
	"time"

	"github.com/google/uuid"
)

type CreateRoleRequest struct {
	Service     string `json:"service"`
	Name        string `json:"name"`
	DisplayName string `json:"display_name"`
	Description string `json:"description"`
	IsSystem    bool   `json:"is_system"`
	IsActive    *bool  `json:"is_active"`
}

type UpdateRoleRequest struct {
	DisplayName *string `json:"display_name"`
	Description *string `json:"description"`
	IsActive    *bool   `json:"is_active"`
}

type ListRolesRequest struct {
	Search   string `json:"search"`
	Service  string `json:"service"`
	IsActive *bool  `json:"is_active"`
	IsSystem *bool  `json:"is_system"`
	Limit    int    `json:"limit"`
	Offset   int    `json:"offset"`
}

type RoleResponse struct {
	ID          uuid.UUID `json:"id"`
	Service     string    `json:"service"`
	Name        string    `json:"name"`
	DisplayName string    `json:"display_name"`
	Description string    `json:"description"`
	IsSystem    bool      `json:"is_system"`
	IsActive    bool      `json:"is_active"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type ListRolesResponse struct {
	Items  []RoleResponse `json:"items"`
	Total  int64          `json:"total"`
	Limit  int            `json:"limit"`
	Offset int            `json:"offset"`
}
