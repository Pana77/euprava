# Backend

The Go API uses Gin and PostgreSQL. It provides health checks, migrations, a public catalog, authenticated publication and notification workflows, and proposed MUP integration endpoints.

## Local setup

Install Go and Docker Desktop. Copy `.env.example` to `.env` in the repository root and replace `CHANGE_ME` in both password fields with the same local password. Keep `.env` out of Git.

From the repository root, start PostgreSQL with `docker compose up -d postgres`. In PowerShell, load the database URL from your local `.env` before running Go commands.

```powershell
$env:DATABASE_URL = (Get-Content .env | Where-Object { $_ -like 'DATABASE_URL=*' }).Substring(13)
Set-Location backend
go run ./cmd/migrate
go run ./cmd/server
```

Visit `http://localhost:8080/health/live` and `http://localhost:8080/health/ready`. Stop the server with Ctrl+C. Return to the repository root and run `docker compose stop postgres` to stop the database while preserving its data.

## Tests

Run `go test ./...` and `go vet ./...` from `backend/`. The migration integration test requires `TEST_DATABASE_URL` pointing to a dedicated disposable PostgreSQL database. Without it, the test is skipped. The test applies migrations twice to check repeatability.

## Catalog demonstration

After starting PostgreSQL and applying migrations, load optional demonstration data with `go run ./cmd/seed` from `backend/` using the same DATABASE_URL. The seed is repeatable and marks its datasets as demonstrations.

Start the server with `go run ./cmd/server`. The frontend development server proxies /api requests to http://localhost:8080. When using the frontend Docker image, the proxy targets host.docker.internal:8080.

Public API documentation is in [OpenAPI](../docs/openapi.yaml). Search supports title, description, category, publisher, date ranges, sorting and pagination. All current datasets support CSV and JSON. Record previews and downloads accept a query filter. Exports are limited to 10000 matching records.
