package rbacclient

import (
	"context"
	"strings"
	"time"

	rbacv1 "github.com/khosrotabar/go-rbac-api/api/gen/go/rbac/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

type grpcClient struct {
	conn        *grpc.ClientConn
	client      rbacv1.RBACServiceClient
	serviceName string
	serviceKey  string
	timeout     time.Duration
}

func newGRPCClient(cfg Config) (*grpcClient, error) {
	transportCredentials := credentials.NewTLS(nil)
	if cfg.GRPCPlaintext {
		transportCredentials = insecure.NewCredentials()
	}

	conn, err := grpc.NewClient(
		strings.TrimSpace(cfg.GRPCAddress),
		grpc.WithTransportCredentials(transportCredentials),
	)
	if err != nil {
		return nil, &Error{Code: CodeGRPCError, Message: "failed to create gRPC client", Err: err}
	}

	return &grpcClient{
		conn:        conn,
		client:      rbacv1.NewRBACServiceClient(conn),
		serviceName: strings.TrimSpace(cfg.ServiceName),
		serviceKey:  strings.TrimSpace(cfg.ServiceKey),
		timeout:     cfg.Timeout,
	}, nil
}

func (c *grpcClient) Authorize(ctx context.Context, req AuthorizeRequest) (*AuthorizeResponse, error) {
	ctxWithMetadata, cancel := c.contextWithMetadata(ctx)
	defer cancel()

	result, err := c.client.Authorize(ctxWithMetadata, &rbacv1.AuthorizeRequest{
		UserId:           req.UserID,
		IdentityProvider: req.IdentityProvider,
		Subject:          req.Subject,
		Service:          req.Service,
		Resource:         req.Resource,
		Action:           req.Action,
		Metadata:         req.Metadata,
	})
	if err != nil {
		return nil, grpcError(err)
	}

	return &AuthorizeResponse{
		Allowed:             result.GetAllowed(),
		Reason:              result.GetReason(),
		Permission:          result.GetPermission(),
		MatchedRoleID:       result.GetMatchedRoleId(),
		MatchedPermissionID: result.GetMatchedPermissionId(),
	}, nil
}

func (c *grpcClient) SyncIdentity(ctx context.Context, req SyncIdentityRequest) (*SyncIdentityResponse, error) {
	ctxWithMetadata, cancel := c.contextWithMetadata(ctx)
	defer cancel()

	result, err := c.client.SyncIdentity(ctxWithMetadata, &rbacv1.SyncIdentityRequest{
		IdentityProvider: req.IdentityProvider,
		Subject:          req.Subject,
		Email:            req.Email,
		Username:         req.Username,
		FirstName:        req.FirstName,
		LastName:         req.LastName,
		IsVerified:       req.IsVerified,
	})
	if err != nil {
		return nil, grpcError(err)
	}

	user := result.GetUser()
	if user == nil {
		return &SyncIdentityResponse{Created: result.GetCreated()}, nil
	}

	return &SyncIdentityResponse{
		Created: result.GetCreated(),
		User: User{
			ID:               user.GetId(),
			Email:            user.GetEmail(),
			Username:         user.GetUsername(),
			FirstName:        user.GetFirstName(),
			LastName:         user.GetLastName(),
			IdentityProvider: user.GetIdentityProvider(),
			ExternalSubject:  user.GetExternalSubject(),
			IsActive:         user.GetIsActive(),
			IsVerified:       user.GetIsVerified(),
		},
	}, nil
}

func (c *grpcClient) IntrospectSession(ctx context.Context, session string) (*IntrospectSessionResponse, error) {
	ctxWithMetadata, cancel := c.contextWithMetadata(ctx)
	defer cancel()

	result, err := c.client.IntrospectSession(ctxWithMetadata, &rbacv1.IntrospectSessionRequest{
		Session: strings.TrimSpace(session),
	})
	if err != nil {
		return nil, grpcError(err)
	}

	return &IntrospectSessionResponse{
		UserID:           result.GetUserId(),
		Email:            result.GetEmail(),
		Username:         result.GetUsername(),
		IdentityProvider: result.GetIdentityProvider(),
		Subject:          result.GetSubject(),
		IsActive:         result.GetIsActive(),
		IsVerified:       result.GetIsVerified(),
	}, nil
}

func (c *grpcClient) Close() error {
	return c.conn.Close()
}

func (c *grpcClient) contextWithMetadata(ctx context.Context) (context.Context, context.CancelFunc) {
	ctxWithTimeout, cancel := context.WithTimeout(ctx, c.timeout)
	ctxWithMetadata := metadata.AppendToOutgoingContext(
		ctxWithTimeout,
		"x-service-name", c.serviceName,
		"x-service-key", c.serviceKey,
	)

	return ctxWithMetadata, cancel
}

func grpcError(err error) error {
	st, ok := status.FromError(err)
	if !ok {
		return &Error{Code: CodeGRPCError, Message: "gRPC request failed", Err: err}
	}

	return &Error{
		Code:       CodeGRPCError,
		Message:    st.Message(),
		StatusCode: int(st.Code()),
		Err:        err,
	}
}
