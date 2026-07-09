# Go RBAC Client SDK

`pkg/rbacclient` lets Go services call RBAC authorization and identity sync without manually writing HTTP or gRPC request code.

## HTTP

```go
client, err := rbacclient.New(rbacclient.Config{
	Transport:   rbacclient.TransportHTTP,
	BaseURL:     "http://localhost:8080",
	ServiceName: "billing-service",
	ServiceKey:  "rbac_sk_...",
})
if err != nil {
	return err
}
defer client.Close()

resp, err := client.Authorize(ctx, rbacclient.AuthorizeRequest{
	IdentityProvider: "local",
	Subject:          "demo-finance-sub",
	Service:          "billing",
	Resource:         "invoices",
	Action:           "approve",
})
if err != nil {
	return err
}
if !resp.Allowed {
	// Valid authorization decision, not an SDK error.
	return nil
}
```

## gRPC

```go
client, err := rbacclient.New(rbacclient.Config{
	Transport:     rbacclient.TransportGRPC,
	GRPCAddress:   "localhost:9090",
	GRPCPlaintext: true,
	ServiceName:   "billing-service",
	ServiceKey:    "rbac_sk_...",
})
if err != nil {
	return err
}
defer client.Close()
```

## Security

Store `ServiceKey` in an environment variable or secret manager. Never expose it to frontend, mobile, browser, or untrusted clients.

`allowed=false` is a valid authorization decision. The SDK returns errors only for network failures, non-success API responses, invalid JSON, or gRPC status errors.
