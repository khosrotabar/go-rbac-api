# Reusable RBAC Authorization Service in Go

## Problem

Microservices often duplicate authorization logic. Complex RBAC in tools like Keycloak can be difficult to customize and operate. Teams need a centralized authorization service that is easy to integrate.

## Solution

Built a standalone RBAC service with REST/gRPC APIs, service authentication, role/permission management, local sessions, external identity sync, audit logs, and a Go SDK.

## Key Technical Decisions

- Separate authentication from authorization.
- Service-aware permissions.
- REST and gRPC APIs.
- Fail-closed middleware.
- Hashed service keys and sessions.
- Postgres relational model.
- Example billing service as integration demo.

## Main Features

- Centralized roles and permissions.
- Runtime authorization checks.
- Local login and session management.
- External identity sync.
- Service-to-service authentication.
- Audit logging.
- Go SDK.
- Billing service example.
- Postman, smoke tests, OpenAPI, and Swagger UI.

## Integration Example

The billing service demonstrates how another backend integrates with RBAC. It receives a user request, identifies the user from a session or demo identity headers, calls RBAC through `pkg/rbacclient`, and only executes the invoice action when RBAC returns `allowed=true`.

## Results

- External services can check permissions with one `Authorize` call.
- Works with local users or external identity providers.
- Reduces repeated authorization code across services.
- Provides a clean foundation for microservice RBAC.

## Tech Stack

Go, Echo, gRPC, PostgreSQL, GORM, Docker, OpenTelemetry, Zap, Postman, OpenAPI.
