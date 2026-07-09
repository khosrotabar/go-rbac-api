# Architecture

Go RBAC API is a centralized authorization service. It owns roles, permissions, assignments, service clients, local sessions, synced identities, and audit logs.

## Components

```mermaid
flowchart LR
    Client[Client / Frontend]
    Admin[Admin / Backoffice]
    Billing[Billing Service Example]
    RBAC_HTTP[RBAC REST API]
    RBAC_GRPC[RBAC gRPC API]
    Services[RBAC Service Layer]
    Repos[Repositories]
    DB[(PostgreSQL)]
    SDK[pkg/rbacclient]
    IdP[Keycloak / External IdP]

    Client --> Billing
    Admin --> RBAC_HTTP
    Billing --> SDK
    SDK --> RBAC_HTTP
    SDK --> RBAC_GRPC
    RBAC_HTTP --> Services
    RBAC_GRPC --> Services
    Services --> Repos
    Repos --> DB
    IdP --> Billing
```

## Runtime Authorization Flow

1. A backend service receives a user request.
2. The backend identifies the user from a local RBAC session or from a validated external JWT.
3. The backend calls RBAC with service credentials.
4. RBAC checks user roles and role permissions.
5. RBAC returns `allowed=true` or `allowed=false`.
6. The backend returns the business response or a `403`.

## Billing Authorization Flow

```mermaid
sequenceDiagram
    participant C as Client
    participant B as Billing Service
    participant R as RBAC Service
    participant DB as PostgreSQL

    C->>B: GET /api/v1/invoices + Authorization session
    B->>R: IntrospectSession + service credentials
    R->>DB: Load session/user
    R-->>B: user_id
    B->>R: Authorize user_id billing.invoices.read
    R->>DB: Check roles/permissions
    R-->>B: allowed true/false
    B-->>C: 200 or 403
```

## Admin Management Flow

Admin APIs use a local RBAC session in the `Authorization` header. Admin requests pass through session authentication and permission middleware before the handler calls the service layer.

## Local Session Flow

Local users log in with email and password. RBAC creates an opaque session, stores only a hash, and returns the plain session once. Later requests use that session in the `Authorization` header.

## External Identity Flow

External services validate JWTs themselves. After validation, they call RBAC with identity details such as `identity_provider`, `subject`, and `email`. RBAC creates or updates the user record and can authorize using the external identity.

## Billing Service Demo Flow

The billing service demonstrates an external microservice. It uses `pkg/rbacclient`, calls RBAC over HTTP or gRPC, and never imports RBAC internal packages or connects to the RBAC database.
