# RBAC Model

## Tables

- `users`: local users and synced external identities.
- `roles`: service-aware roles such as `billing.finance_manager`.
- `permissions`: service-aware permissions such as `billing.invoices.approve`.
- `user_roles`: user-to-role assignments.
- `role_permissions`: role-to-permission assignments.
- `service_clients`: backend clients allowed to call runtime APIs.
- `auth_sessions`: hashed local sessions.
- `audit_logs`: authorization and admin event records.

## Service-Aware Roles

Roles include a `service` field. A role can be global or scoped to a service domain such as `billing`.

## Service-Aware Permissions

Permissions are built from:

```text
service.resource.action
```

Examples:

- `billing.invoices.read`
- `billing.invoices.approve`
- `billing.invoices.delete`

## Access Through Roles

Users do not receive permissions directly. A user receives roles through `user_roles`, and roles receive permissions through `role_permissions`.

Example:

```text
User: finance@example.com
Role: billing.finance_manager
Permissions:
- billing.invoices.read
- billing.invoices.approve
```

Result:

- can read invoices
- can approve invoices
- cannot delete invoices

## Authorization Response

Authorization returns `allowed=false` for normal denial cases instead of treating the denial as an HTTP error. This lets calling services distinguish a valid authorization decision from an unavailable RBAC service.
