package param

import (
	"time"

	"github.com/google/uuid"
)

type LoginRequest struct {
	Email     string `json:"email"`
	Password  string `json:"password"`
	IPAddress string `json:"-"`
	UserAgent string `json:"-"`
}

type SessionResponse struct {
	Session string `json:"session"`
}

type RefreshSessionRequest struct {
	Session   string `json:"-"`
	IPAddress string `json:"-"`
	UserAgent string `json:"-"`
}

type IntrospectSessionRequest struct {
	Session string `json:"-"`
}

type IntrospectSessionResponse struct {
	UserID           string `json:"user_id"`
	Email            string `json:"email"`
	Username         string `json:"username"`
	IdentityProvider string `json:"identity_provider"`
	Subject          string `json:"subject"`
	IsActive         bool   `json:"is_active"`
	IsVerified       bool   `json:"is_verified"`
}

type AuthenticatedAdminSession struct {
	SessionID        uuid.UUID `json:"session_id"`
	UserID           uuid.UUID `json:"user_id"`
	Email            string    `json:"email"`
	Username         string    `json:"username"`
	IdentityProvider string    `json:"identity_provider"`
	ExternalSubject  string    `json:"external_subject"`
}

type LogoutRequest struct {
	SessionID uuid.UUID `json:"-"`
}

type SessionItemResponse struct {
	ID                  uuid.UUID  `json:"id"`
	AccessExpiresAt     time.Time  `json:"access_expires_at"`
	RefreshExpiresAt    time.Time  `json:"refresh_expires_at"`
	RevokedAt           *time.Time `json:"revoked_at"`
	ReplacedBySessionID *uuid.UUID `json:"replaced_by_session_id"`
	LastUsedAt          *time.Time `json:"last_used_at"`
	IPAddress           string     `json:"ip_address"`
	UserAgent           string     `json:"user_agent"`
	CreatedAt           time.Time  `json:"created_at"`
	UpdatedAt           time.Time  `json:"updated_at"`
}

type ListMySessionsRequest struct {
	UserID uuid.UUID `json:"-"`
	Limit  int       `json:"limit"`
	Offset int       `json:"offset"`
}

type ListMySessionsResponse struct {
	Items  []SessionItemResponse `json:"items"`
	Total  int64                 `json:"total"`
	Limit  int                   `json:"limit"`
	Offset int                   `json:"offset"`
}

type RevokeSessionRequest struct {
	UserID    uuid.UUID `json:"-"`
	SessionID uuid.UUID `json:"-"`
}

type LogoutAllRequest struct {
	UserID           uuid.UUID `json:"-"`
	CurrentSessionID uuid.UUID `json:"-"`
	KeepCurrent      bool      `json:"keep_current"`
}
