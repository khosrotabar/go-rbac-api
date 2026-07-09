# gRPC Testing In Postman

This guide explains how to test the RBAC gRPC API from Postman.

## Start The Server

```bash
go run ./cmd/grpcserver
```

The default local gRPC address is:

```text
localhost:9090
```

## Create A gRPC Request

1. Open Postman.
2. Select `New`.
3. Select `gRPC Request`.
4. Set server URL to `localhost:9090`.
5. Use plaintext / disable TLS for local development.
6. Use server reflection, or import `api/proto/rbac/v1/rbac.proto`.
7. Select service `rbac.v1.RBACService`.

## Metadata

All RBAC gRPC methods are protected with service-to-service authentication. Add this metadata:

```text
x-service-name: billing-service
x-service-key: rbac_sk_demo_billing_service_key
```

This metadata authenticates the calling backend service. It is not the user session.

## Methods

### Authorize

Approve example, expected `allowed: true`:

```json
{
  "identity_provider": "local",
  "subject": "demo-finance-sub",
  "service": "billing",
  "resource": "invoices",
  "action": "approve"
}
```

Denied example, expected `allowed: false`:

```json
{
  "identity_provider": "local",
  "subject": "demo-finance-sub",
  "service": "billing",
  "resource": "invoices",
  "action": "delete"
}
```

### SyncIdentity

```json
{
  "identity_provider": "keycloak",
  "subject": "postman-grpc-keycloak-user-sub",
  "email": "postman-grpc-keycloak@example.com",
  "username": "postman_grpc_keycloak",
  "first_name": "Postman",
  "last_name": "Grpc",
  "is_verified": true
}
```

### IntrospectSession

```json
{
  "session": "PASTE_FINANCE_SESSION_HERE"
}
```

Get `PASTE_FINANCE_SESSION_HERE` from the REST Postman request `Auth - Sessions / Finance Login`, then copy the saved session value into the gRPC message manually.

For introspection:

- gRPC metadata authenticates the service client.
- The `session` field is the user session being introspected.
- Do not put the user session in gRPC metadata.

## Example File

Message examples are also available in:

```text
postman/grpc-message-examples.json
```
