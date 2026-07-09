package rbacclient

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"time"
)

type httpClient struct {
	baseURL     string
	serviceName string
	serviceKey  string
	timeout     time.Duration
	client      *http.Client
}

type apiResponse[T any] struct {
	Success bool      `json:"success"`
	Data    T         `json:"data"`
	Error   *apiError `json:"error"`
}

type apiError struct {
	Code    string   `json:"code"`
	Message string   `json:"message"`
	Details []string `json:"details"`
}

type httpAuthorizeRequest struct {
	UserID           string            `json:"user_id,omitempty"`
	IdentityProvider string            `json:"identity_provider,omitempty"`
	Subject          string            `json:"subject,omitempty"`
	Service          string            `json:"service"`
	Resource         string            `json:"resource"`
	Action           string            `json:"action"`
	Metadata         map[string]string `json:"metadata,omitempty"`
}

type httpAuthorizeResponse struct {
	Allowed             bool   `json:"allowed"`
	Reason              string `json:"reason"`
	Permission          string `json:"permission"`
	MatchedRoleID       string `json:"matched_role_id"`
	MatchedPermissionID string `json:"matched_permission_id"`
}

type httpSyncIdentityRequest struct {
	IdentityProvider string `json:"identity_provider"`
	Subject          string `json:"subject"`
	Email            string `json:"email"`
	Username         string `json:"username,omitempty"`
	FirstName        string `json:"first_name,omitempty"`
	LastName         string `json:"last_name,omitempty"`
	IsVerified       *bool  `json:"is_verified,omitempty"`
}

type httpSyncIdentityResponse struct {
	User    httpUser `json:"user"`
	Created bool     `json:"created"`
}

type httpUser struct {
	ID               string `json:"id"`
	Email            string `json:"email"`
	Username         string `json:"username"`
	FirstName        string `json:"first_name"`
	LastName         string `json:"last_name"`
	IdentityProvider string `json:"identity_provider"`
	ExternalSubject  string `json:"external_subject"`
	IsActive         bool   `json:"is_active"`
	IsVerified       bool   `json:"is_verified"`
}

type httpIntrospectSessionResponse struct {
	UserID           string `json:"user_id"`
	Email            string `json:"email"`
	Username         string `json:"username"`
	IdentityProvider string `json:"identity_provider"`
	Subject          string `json:"subject"`
	IsActive         bool   `json:"is_active"`
	IsVerified       bool   `json:"is_verified"`
}

func newHTTPClient(cfg Config) *httpClient {
	return &httpClient{
		baseURL:     strings.TrimRight(strings.TrimSpace(cfg.BaseURL), "/"),
		serviceName: strings.TrimSpace(cfg.ServiceName),
		serviceKey:  strings.TrimSpace(cfg.ServiceKey),
		timeout:     cfg.Timeout,
		client:      &http.Client{Timeout: cfg.Timeout},
	}
}

func (c *httpClient) Authorize(ctx context.Context, req AuthorizeRequest) (*AuthorizeResponse, error) {
	httpReq := httpAuthorizeRequest{
		UserID:           req.UserID,
		IdentityProvider: req.IdentityProvider,
		Subject:          req.Subject,
		Service:          req.Service,
		Resource:         req.Resource,
		Action:           req.Action,
		Metadata:         req.Metadata,
	}

	result, err := doJSON[httpAuthorizeRequest, httpAuthorizeResponse](c, ctx, "/api/v1/authorize", httpReq)
	if err != nil {
		return nil, err
	}

	return &AuthorizeResponse{
		Allowed:             result.Allowed,
		Reason:              result.Reason,
		Permission:          result.Permission,
		MatchedRoleID:       result.MatchedRoleID,
		MatchedPermissionID: result.MatchedPermissionID,
	}, nil
}

func (c *httpClient) SyncIdentity(ctx context.Context, req SyncIdentityRequest) (*SyncIdentityResponse, error) {
	httpReq := httpSyncIdentityRequest{
		IdentityProvider: req.IdentityProvider,
		Subject:          req.Subject,
		Email:            req.Email,
		Username:         req.Username,
		FirstName:        req.FirstName,
		LastName:         req.LastName,
		IsVerified:       req.IsVerified,
	}

	result, err := doJSON[httpSyncIdentityRequest, httpSyncIdentityResponse](c, ctx, "/api/v1/identities/sync", httpReq)
	if err != nil {
		return nil, err
	}

	return &SyncIdentityResponse{
		Created: result.Created,
		User: User{
			ID:               result.User.ID,
			Email:            result.User.Email,
			Username:         result.User.Username,
			FirstName:        result.User.FirstName,
			LastName:         result.User.LastName,
			IdentityProvider: result.User.IdentityProvider,
			ExternalSubject:  result.User.ExternalSubject,
			IsActive:         result.User.IsActive,
			IsVerified:       result.User.IsVerified,
		},
	}, nil
}

func (c *httpClient) IntrospectSession(ctx context.Context, session string) (*IntrospectSessionResponse, error) {
	result, err := doJSONWithHeaders[map[string]any, httpIntrospectSessionResponse](
		c,
		ctx,
		"/api/v1/auth/introspect",
		map[string]any{},
		map[string]string{"X-User-Session": strings.TrimSpace(session)},
	)
	if err != nil {
		return nil, err
	}

	return &IntrospectSessionResponse{
		UserID:           result.UserID,
		Email:            result.Email,
		Username:         result.Username,
		IdentityProvider: result.IdentityProvider,
		Subject:          result.Subject,
		IsActive:         result.IsActive,
		IsVerified:       result.IsVerified,
	}, nil
}

func (c *httpClient) Close() error {
	return nil
}

func doJSON[Req any, Resp any](c *httpClient, ctx context.Context, path string, payload Req) (*Resp, error) {
	return doJSONWithHeaders[Req, Resp](c, ctx, path, payload, nil)
}

func doJSONWithHeaders[Req any, Resp any](c *httpClient, ctx context.Context, path string, payload Req, headers map[string]string) (*Resp, error) {
	ctxWithTimeout, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	body, err := json.Marshal(payload)
	if err != nil {
		return nil, &Error{Code: CodeInvalidJSON, Message: "failed to encode request", Err: err}
	}

	req, err := http.NewRequestWithContext(ctxWithTimeout, http.MethodPost, c.baseURL+path, bytes.NewReader(body))
	if err != nil {
		return nil, &Error{Code: CodeRequestFailed, Message: "failed to build request", Err: err}
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Service-Name", c.serviceName)
	req.Header.Set("X-Service-Key", c.serviceKey)
	for key, value := range headers {
		req.Header.Set(key, value)
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, &Error{Code: CodeNetworkFailure, Message: "request failed", Err: err}
	}
	defer resp.Body.Close()

	responseBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, &Error{Code: CodeRequestFailed, Message: "failed to read response", StatusCode: resp.StatusCode, Err: err}
	}

	var envelope apiResponse[Resp]
	if err := json.Unmarshal(responseBody, &envelope); err != nil {
		return nil, &Error{Code: CodeInvalidJSON, Message: "failed to decode response", StatusCode: resp.StatusCode, Err: err}
	}

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return nil, errorFromEnvelope(resp.StatusCode, envelope.Error)
	}
	if !envelope.Success {
		return nil, errorFromEnvelope(resp.StatusCode, envelope.Error)
	}

	return &envelope.Data, nil
}

func errorFromEnvelope(statusCode int, apiErr *apiError) error {
	if apiErr != nil {
		return sdkErrorFromAPI(statusCode, apiErr)
	}

	return &Error{
		Code:       CodeHTTPError,
		Message:    http.StatusText(statusCode),
		StatusCode: statusCode,
	}
}

func sdkErrorFromAPI(statusCode int, apiErr *apiError) error {
	return &Error{
		Code:       apiErr.Code,
		Message:    apiErr.Message,
		StatusCode: statusCode,
	}
}
