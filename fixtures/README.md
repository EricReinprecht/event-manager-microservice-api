# Development fixtures

From the project root, start/rebuild the development API and then load fixtures:

```powershell
docker compose --env-file .env.dev -f docker-compose.dev.yaml up -d --build dev.api dev.frontend
docker compose --env-file .env.dev -f docker-compose.dev.yaml exec dev.api ./fixtures
```

The API must have finished its normal database migrations before loading fixtures.
The command runs all fixtures in one transaction and can be repeated without
duplicating users or resetting existing passwords. Conflicting accounts cause
the transaction to roll back.

Login: `test@example.com` (username `testuser`), password: `tesxt1234!`.
The user has the DEFAULT role and an already verified email.

For local Go development, run `go run ./cmd/fixtures` from the API directory
with `APP_ENV=development` and the database connection environment configured.
The fixture command refuses to run outside development.

Development Compose explicitly sets `APP_ENV=development` and builds the
frontend with `VITE_APP_ENV=development`. Password strength requirements are
disabled for registration, reset and change-password in development; passwords
must still be nonempty and fit bcrypt's 72-byte limit. Production Compose
explicitly uses production settings, preserving the existing strength checks
and 12-character minimum. Rebuild both images after changing these settings.
