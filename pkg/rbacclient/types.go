package rbacclient

import (
	"context"
	"time"
)

type Transport string

const (
	TransportHTTP Transport = "http"
	TransportGRPC Transport = "grpc"
)

type Config struct {
	Transport Transport

	BaseURL       string
	GRPCAddress   string
	GRPCPlaintext bool

	ServiceName string
	ServiceKey  string

	Timeout time.Duration
}

type Client interface {
	Authorize(ctx context.Context, req AuthorizeRequest) (*AuthorizeResponse, error)
	SyncIdentity(ctx context.Context, req SyncIdentityRequest) (*SyncIdentityResponse, error)
	IntrospectSession(ctx context.Context, session string) (*IntrospectSessionResponse, error)
	Close() error
}

type AuthorizeRequest struct {
	UserID string

	IdentityProvider string
	Subject          string

	Service  string
	Resource string
	Action   string

	Metadata map[string]string
}

type AuthorizeResponse struct {
	Allowed             bool
	Reason              string
	Permission          string
	MatchedRoleID       string
	MatchedPermissionID string
}

type SyncIdentityRequest struct {
	IdentityProvider string
	Subject          string
	Email            string
	Username         string
	FirstName        string
	LastName         string
	IsVerified       *bool
}

type User struct {
	ID               string
	Email            string
	Username         string
	FirstName        string
	LastName         string
	IdentityProvider string
	ExternalSubject  string
	IsActive         bool
	IsVerified       bool
}

type SyncIdentityResponse struct {
	User    User
	Created bool
}

type IntrospectSessionResponse struct {
	UserID           string
	Email            string
	Username         string
	IdentityProvider string
	Subject          string
	IsActive         bool
	IsVerified       bool
}
