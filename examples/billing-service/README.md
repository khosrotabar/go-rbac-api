# Example Billing Service

This is an external microservice example that consumes the RBAC service through `pkg/rbacclient`.

It does not:

- Access the RBAC database.
- Import RBAC internal packages.
- Use RBAC repositories, services, or models.

It only uses `pkg/rbacclient`, the same way another Go backend service would.

## Behavior

The billing service exposes invoice routes on port `8081`:

- `GET /api/v1/invoices` requires `billing.invoices.read`
- `POST /api/v1/invoices` requires `billing.invoices.create`
- `POST /api/v1/invoices/:id/approve` requires `billing.invoices.approve`
- `DELETE /api/v1/invoices/:id` requires `billing.invoices.delete`

Invoices are stored in memory. The service starts with:

- `inv_001`
- `inv_002`

## Auth Modes

The billing service supports two local auth modes.

### RBAC Session Auth

Pass a user session from the RBAC login API in the `Authorization` header:

```text
Authorization: rbac_sess_...
```

Billing calls `pkg/rbacclient.IntrospectSession`, stores the returned RBAC user identity in request context, and authorizes invoice actions by `user_id`.

Example login for the local finance user:

```bash
SESSION=$(curl -s -X POST 'http://localhost:8080/api/v1/auth/login' \
  -H 'Content-Type: application/json' \
  -d '{"email":"finance@example.com","password":"Finance@123456!"}' \
  | jq -r '.data.session')
```

Then call billing with the session:

```bash
curl 'http://localhost:8081/api/v1/invoices' \
  -H "Authorization: $SESSION"
```

If the RBAC access session is expired or the session is invalid, billing returns `401 AUTH_SESSION_EXPIRED`. If RBAC is unavailable, billing returns `503 RBAC_UNAVAILABLE`.

### Fake Header Auth

For local development, user identity is simulated with headers:

```text
X-Identity-Provider: local
X-User-Subject: demo-finance-sub
```

Both fake identity headers are required. If `Authorization` is missing and either fake identity header is missing, billing returns `401 AUTH_REQUIRED`.

Billing does not default to any demo user. Missing identity always fails closed.

In production, this identity should come from validated JWT claims, such as a Keycloak `sub` claim. Do not trust these headers in production.

Billing does not refresh user sessions automatically. If a session expires, the client should call RBAC `POST /api/v1/auth/refresh` with the old session, then retry billing with the new session.

## Config

Environment variables:

```text
BILLING_PORT=8081
RBAC_TRANSPORT=grpc
RBAC_HTTP_BASE_URL=http://localhost:8080
RBAC_GRPC_ADDRESS=localhost:9090
RBAC_GRPC_PLAINTEXT=true
RBAC_SERVICE_NAME=billing-service
RBAC_SERVICE_KEY=rbac_sk_demo_billing_service_key
```

Default RBAC transport is gRPC. Set `RBAC_TRANSPORT=http` to use the REST API through the same SDK.

Store `RBAC_SERVICE_KEY` in an environment variable or secret manager. Never expose it to browsers, frontend apps, or mobile clients.

## Run RBAC

Start Postgres:

```bash
docker compose up -d
```

Run migrations and seed demo data:

```bash
go run ./cmd/migrator
go run ./cmd/seed
```

Start the gRPC RBAC server:

```bash
go run ./cmd/grpcserver
```

## Run Billing Service

```bash
go run ./examples/billing-service/cmd/server
```

## Test

The examples below use fake header auth. You can also replace the two fake identity headers with `Authorization: $SESSION` after logging in as one of the demo users:

```text
finance@example.com Finance@123456!
viewer@example.com  Viewer@123456!
```

Finance can read invoices:

```bash
curl 'http://localhost:8081/api/v1/invoices' \
  -H 'X-Identity-Provider: local' \
  -H 'X-User-Subject: demo-finance-sub'
```

Expected: `success: true`.

Finance can approve invoices:

```bash
curl -X POST 'http://localhost:8081/api/v1/invoices/inv_001/approve' \
  -H 'X-Identity-Provider: local' \
  -H 'X-User-Subject: demo-finance-sub'
```

Expected: `success: true`.

Finance cannot delete invoices:

```bash
curl -X DELETE 'http://localhost:8081/api/v1/invoices/inv_001' \
  -H 'X-Identity-Provider: local' \
  -H 'X-User-Subject: demo-finance-sub'
```

Expected: `403 permission denied`.

Viewer can read invoices:

```bash
curl 'http://localhost:8081/api/v1/invoices' \
  -H 'X-Identity-Provider: local' \
  -H 'X-User-Subject: demo-viewer-sub'
```

Expected: `success: true`.

Viewer cannot approve invoices:

```bash
curl -X POST 'http://localhost:8081/api/v1/invoices/inv_001/approve' \
  -H 'X-Identity-Provider: local' \
  -H 'X-User-Subject: demo-viewer-sub'
```

Expected: `403 permission denied`.
