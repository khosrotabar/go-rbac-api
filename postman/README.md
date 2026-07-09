# Go RBAC API Postman Files

## Import

1. Open Postman.
2. Import `postman/go-rbac-api.postman_collection.json`.
3. Import environment `postman/go-rbac-api.local.postman_environment.json`.
4. Select environment `Go RBAC API - Local`.

## Required Services

Terminal 1:

```bash
docker compose up -d
```

Terminal 2:

```bash
go run ./cmd/httpserver
```

Terminal 3:

```bash
go run ./cmd/grpcserver
```

Terminal 4:

```bash
go run ./examples/billing-service/cmd/server
```

Before running the collection, make sure demo data exists:

```bash
go run ./cmd/seed
```

## Recommended Run Order

1. Health / GET Health
2. Auth - Sessions / Admin Login
3. Auth - Sessions / Finance Login
4. Auth - Sessions / Viewer Login
5. Optional: Auth - Sessions / Refresh Finance Session
6. Optional: Auth - Sessions / Refresh Viewer Session
7. Service Auth - Runtime APIs
8. Admin folders
9. Billing Service Demo
10. Audit Logs
11. Negative Tests
12. Destructive / Run Last

## Notes

- Admin APIs use `Authorization: {{admin_session}}`.
- Runtime service APIs use `X-Service-Name` and `X-Service-Key`.
- Billing local session mode uses `Authorization: {{finance_session}}` or `Authorization: {{viewer_session}}`.
- Fake billing demo mode uses both `X-Identity-Provider` and `X-User-Subject`.
- Billing no longer defaults to a demo identity; missing session/fake headers return `401`.
- Billing no-auth requests should fail now.
- `/api/v1/auth/refresh` is not admin-only. Finance and viewer sessions can be refreshed while their refresh lifetime is valid.
- gRPC tests are done through Postman's gRPC request UI using `postman/grpc-postman-guide.md`.
- Duplicate-prone create requests accept conflict responses so repeated local runs do not fail the whole workflow.
- Requests in `Destructive / Run Last` invalidate `admin_session`; run them only at the end.
