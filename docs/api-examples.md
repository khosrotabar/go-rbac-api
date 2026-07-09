# API Examples

## Admin Login

```bash
ADMIN_SESSION=$(curl -s -X POST 'http://localhost:8080/api/v1/auth/login' \
  -H 'Content-Type: application/json' \
  -d '{"email":"admin@example.com","password":"Admin@123456!"}' | jq -r '.data.session')
```

## Refresh Session

```bash
curl -X POST 'http://localhost:8080/api/v1/auth/refresh' \
  -H "Authorization: $ADMIN_SESSION"
```

## List Users

```bash
curl 'http://localhost:8080/api/v1/users' \
  -H "Authorization: $ADMIN_SESSION"
```

## Create Local User

```bash
curl -X POST 'http://localhost:8080/api/v1/users' \
  -H 'Content-Type: application/json' \
  -H "Authorization: $ADMIN_SESSION" \
  -d '{"email":"demo@example.com","username":"demo","password":"Demo@123456!","first_name":"Demo","last_name":"User"}'
```

## Create Role

```bash
curl -X POST 'http://localhost:8080/api/v1/roles' \
  -H 'Content-Type: application/json' \
  -H "Authorization: $ADMIN_SESSION" \
  -d '{"service":"billing","name":"finance_manager","display_name":"Finance Manager"}'
```

## Create Permission

```bash
curl -X POST 'http://localhost:8080/api/v1/permissions' \
  -H 'Content-Type: application/json' \
  -H "Authorization: $ADMIN_SESSION" \
  -d '{"service":"billing","resource":"invoices","action":"approve","display_name":"Approve invoices"}'
```

## Assign Role To User

```bash
curl -X POST "http://localhost:8080/api/v1/users/$USER_ID/roles/$ROLE_ID" \
  -H "Authorization: $ADMIN_SESSION"
```

## Assign Permission To Role

```bash
curl -X POST "http://localhost:8080/api/v1/roles/$ROLE_ID/permissions/$PERMISSION_ID" \
  -H "Authorization: $ADMIN_SESSION"
```

## Service Authorize Allowed

```bash
curl -X POST 'http://localhost:8080/api/v1/authorize' \
  -H 'Content-Type: application/json' \
  -H 'X-Service-Name: billing-service' \
  -H 'X-Service-Key: rbac_sk_demo_billing_service_key' \
  -d '{"identity_provider":"local","subject":"demo-finance-sub","service":"billing","resource":"invoices","action":"approve"}'
```

## Service Authorize Denied

```bash
curl -X POST 'http://localhost:8080/api/v1/authorize' \
  -H 'Content-Type: application/json' \
  -H 'X-Service-Name: billing-service' \
  -H 'X-Service-Key: rbac_sk_demo_billing_service_key' \
  -d '{"identity_provider":"local","subject":"demo-finance-sub","service":"billing","resource":"invoices","action":"delete"}'
```

## Sync Identity

```bash
curl -X POST 'http://localhost:8080/api/v1/identities/sync' \
  -H 'Content-Type: application/json' \
  -H 'X-Service-Name: billing-service' \
  -H 'X-Service-Key: rbac_sk_demo_billing_service_key' \
  -d '{"identity_provider":"local","subject":"demo-finance-sub","email":"finance@example.com","username":"finance"}'
```

## Introspect Session

```bash
curl -X POST 'http://localhost:8080/api/v1/auth/introspect' \
  -H 'X-Service-Name: billing-service' \
  -H 'X-Service-Key: rbac_sk_demo_billing_service_key' \
  -H "X-User-Session: $ADMIN_SESSION"
```

## Billing Service Read

```bash
curl 'http://localhost:8081/api/v1/invoices' \
  -H "Authorization: $ADMIN_SESSION"
```

## Billing Service Approve

```bash
curl -X POST 'http://localhost:8081/api/v1/invoices/inv_001/approve' \
  -H "Authorization: $ADMIN_SESSION"
```

## Billing Service Denied Delete

```bash
curl -X DELETE 'http://localhost:8081/api/v1/invoices/inv_001' \
  -H "Authorization: $ADMIN_SESSION"
```
