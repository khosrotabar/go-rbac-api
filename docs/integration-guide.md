# Integration Guide

External services should integrate through `pkg/rbacclient`. They should not import RBAC internal packages and should not connect directly to the RBAC database.

## gRPC Client

```go
client, err := rbacclient.New(rbacclient.Config{
	Transport:     rbacclient.TransportGRPC,
	GRPCAddress:   "localhost:9090",
	GRPCPlaintext: true,
	ServiceName:   "billing-service",
	ServiceKey:    os.Getenv("RBAC_SERVICE_KEY"),
})
if err != nil {
	return err
}

resp, err := client.Authorize(ctx, rbacclient.AuthorizeRequest{
	UserID:   userID,
	Service:  "billing",
	Resource: "invoices",
	Action:   "approve",
})
if err != nil {
	return status503()
}
if !resp.Allowed {
	return status403()
}
```

## HTTP Client

Configure the SDK with `TransportHTTP` and `HTTPBaseURL`:

```go
client, err := rbacclient.New(rbacclient.Config{
	Transport:   rbacclient.TransportHTTP,
	HTTPBaseURL: "http://localhost:8080",
	ServiceName: "billing-service",
	ServiceKey:  os.Getenv("RBAC_SERVICE_KEY"),
})
```

## Authorization Middleware Pattern

1. Identify the user.
2. Call `Authorize`.
3. Return `503` if RBAC cannot be reached.
4. Return `403` if RBAC responds with `allowed=false`.
5. Continue only when `allowed=true`.

## SyncIdentity Pattern

Use `SyncIdentity` after validating an external JWT:

```go
_, err := client.SyncIdentity(ctx, rbacclient.SyncIdentityRequest{
	IdentityProvider: "keycloak",
	Subject:          claims.Subject,
	Email:            claims.Email,
	Username:         claims.PreferredUsername,
})
```

## IntrospectSession Pattern

Use `IntrospectSession` when a client sends a local RBAC session to another backend service.

## Fail-Closed Rules

- Missing user identity returns `401`.
- RBAC client errors return `503`.
- `allowed=false` returns `403`.
- Services must not assume access when RBAC is unavailable.
