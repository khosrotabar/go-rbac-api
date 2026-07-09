# Security Notes

- Never expose service keys to frontend, mobile, browser, or untrusted clients.
- Store service keys in a secret manager or environment variables.
- Use TLS in production.
- Consider mTLS between services.
- Add API key rotation before production use.
- Sessions are opaque and stored hashed.
- Passwords are hashed.
- Audit logs should never include secrets.
- Authorization must fail closed.
- Billing demo fake header mode is not production authentication.
- External JWTs must be validated by the calling service before `SyncIdentity` or `Authorize`.
- Plain service keys are returned only once.
- Session strings should be treated like credentials.
