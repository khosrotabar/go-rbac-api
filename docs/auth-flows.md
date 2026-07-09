# Auth Flows

## Admin Session Flow

1. Admin calls `POST /api/v1/auth/login`.
2. RBAC validates email and password.
3. RBAC creates a hashed local session.
4. Admin sends `Authorization: rbac_sess_...` to protected admin APIs.

Admin session and service key are different credentials. Admin sessions represent users. Service keys represent trusted backend services.

## Local User Session Flow

Local users can use the same login/session mechanism. External services such as the billing demo may introspect local sessions through RBAC before authorizing actions.

## Refresh Flow

Refresh uses:

```text
Authorization: rbac_sess_...
```

Refresh is not admin-only. Any local user session can be refreshed while the refresh expiry is valid.

## Service-to-Service Auth Flow

External services call runtime RBAC APIs with:

```text
X-Service-Name: billing-service
X-Service-Key: rbac_sk_...
```

Service identity and user identity are different. The service credentials authenticate the calling backend. The request body or session identifies the user being authorized.

## External Identity Sync Flow

1. A service validates an external JWT.
2. The service extracts `sub`, email, username, and profile fields.
3. The service calls `SyncIdentity`.
4. RBAC creates or updates the user.
5. The service calls `Authorize`.

## Billing Local Session Flow

The billing service accepts a local RBAC session in `Authorization`. It introspects that session through RBAC using service credentials, then calls `Authorize` for the route permission.

## Billing Fake Header Flow

For local demos only, billing can use:

```text
X-Identity-Provider: local
X-User-Subject: demo-finance-sub
```

Fake headers are not production authentication. Production should use a validated JWT or a local RBAC session.
