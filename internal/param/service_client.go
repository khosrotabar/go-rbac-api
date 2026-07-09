package param

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"
)

type CreateServiceClientRequest struct {
	Name        string         `json:"name"`
	DisplayName string         `json:"display_name"`
	Description string         `json:"description"`
	IsActive    *bool          `json:"is_active"`
	Metadata    datatypes.JSON `json:"metadata"`
}

type CreateServiceClientResponse struct {
	Client ServiceClientResponse `json:"client"`
	APIKey string                `json:"api_key"`
}

type ServiceClientResponse struct {
	ID          uuid.UUID      `json:"id"`
	Name        string         `json:"name"`
	DisplayName string         `json:"display_name"`
	Description string         `json:"description"`
	KeyPrefix   string         `json:"key_prefix"`
	IsActive    bool           `json:"is_active"`
	LastUsedAt  *time.Time     `json:"last_used_at,omitempty"`
	Metadata    datatypes.JSON `json:"metadata"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
}

type ListServiceClientsRequest struct {
	Search   string `json:"search"`
	IsActive *bool  `json:"is_active"`
	Limit    int    `json:"limit"`
	Offset   int    `json:"offset"`
}

type ListServiceClientsResponse struct {
	Items  []ServiceClientResponse `json:"items"`
	Total  int64                   `json:"total"`
	Limit  int                     `json:"limit"`
	Offset int                     `json:"offset"`
}

type AuthenticatedServiceClient struct {
	ID       uuid.UUID `json:"id"`
	Name     string    `json:"name"`
	IsActive bool      `json:"is_active"`
}
