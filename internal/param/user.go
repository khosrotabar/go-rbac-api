package param

import (
	"time"

	"github.com/google/uuid"
)

type CreateUserRequest struct {
	Email            string `json:"email"`
	Username         string `json:"username"`
	Password         string `json:"password,omitempty"`
	IdentityProvider string `json:"identity_provider,omitempty"`
	ExternalSubject  string `json:"external_subject,omitempty"`
	FirstName        string `json:"first_name"`
	LastName         string `json:"last_name"`
	IsActive         *bool  `json:"is_active"`
	IsVerified       *bool  `json:"is_verified"`
}

type UpdateUserRequest struct {
	Email            *string `json:"email"`
	Username         *string `json:"username"`
	IdentityProvider *string `json:"identity_provider"`
	ExternalSubject  *string `json:"external_subject"`
	FirstName        *string `json:"first_name"`
	LastName         *string `json:"last_name"`
	IsActive         *bool   `json:"is_active"`
	IsVerified       *bool   `json:"is_verified"`
}

type ListUsersRequest struct {
	Search   string `json:"search"`
	Email    string `json:"email"`
	Username string `json:"username"`
	IsActive *bool  `json:"is_active"`
	Limit    int    `json:"limit"`
	Offset   int    `json:"offset"`
}

type UserResponse struct {
	ID               uuid.UUID  `json:"id"`
	Email            string     `json:"email"`
	Username         string     `json:"username"`
	IdentityProvider string     `json:"identity_provider"`
	ExternalSubject  string     `json:"external_subject"`
	FirstName        string     `json:"first_name"`
	LastName         string     `json:"last_name"`
	IsActive         bool       `json:"is_active"`
	IsVerified       bool       `json:"is_verified"`
	LastLoginAt      *time.Time `json:"last_login_at,omitempty"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`
}

type ListUsersResponse struct {
	Items  []UserResponse `json:"items"`
	Total  int64          `json:"total"`
	Limit  int            `json:"limit"`
	Offset int            `json:"offset"`
}
