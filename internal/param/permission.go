package param

import (
	"time"

	"github.com/google/uuid"
)

type CreatePermissionRequest struct {
	Service     string `json:"service"`
	Resource    string `json:"resource"`
	Action      string `json:"action"`
	DisplayName string `json:"display_name"`
	Description string `json:"description"`
	IsSystem    bool   `json:"is_system"`
	IsActive    *bool  `json:"is_active"`
}

type UpdatePermissionRequest struct {
	DisplayName *string `json:"display_name"`
	Description *string `json:"description"`
	IsActive    *bool   `json:"is_active"`
}

type ListPermissionsRequest struct {
	Search   string `json:"search"`
	Service  string `json:"service"`
	Resource string `json:"resource"`
	Action   string `json:"action"`
	IsActive *bool  `json:"is_active"`
	IsSystem *bool  `json:"is_system"`
	Limit    int    `json:"limit"`
	Offset   int    `json:"offset"`
}

type PermissionResponse struct {
	ID          uuid.UUID `json:"id"`
	Service     string    `json:"service"`
	Resource    string    `json:"resource"`
	Action      string    `json:"action"`
	Name        string    `json:"name"`
	DisplayName string    `json:"display_name"`
	Description string    `json:"description"`
	IsSystem    bool      `json:"is_system"`
	IsActive    bool      `json:"is_active"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type ListPermissionsResponse struct {
	Items  []PermissionResponse `json:"items"`
	Total  int64                `json:"total"`
	Limit  int                  `json:"limit"`
	Offset int                  `json:"offset"`
}
