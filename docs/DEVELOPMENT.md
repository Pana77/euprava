# Development

For a complete containerized demonstration, use the [Windows deployment guide](DEPLOYMENT.md). The app profile runs migrations automatically.

## Prerequisites
Use Go compatible with `backend/go.mod`, Node.js 24 with npm, and Docker Desktop with Compose. Versions are documented in [versions](versions.md). Windows examples use PowerShell.

## Local startup
From the repository root, copy `.env.example` to `.env` and replace both occurrences of `CHANGE_ME` with the same local password. Use a URL-encoded password in DATABASE_URL if it contains reserved URL characters. Never commit the environment file.

```powershell
Copy-Item .env.example .env
# Edit .env before continuing.
docker compose up -d postgres
$env:DATABASE_URL = (Get-Content .env | Where-Object { $_ -like 'DATABASE_URL=*' }).Substring(13)
Set-Location backend
go run ./cmd/migrate
go run ./cmd/seed
go run ./cmd/server
```

The seed command is optional and inserts labeled demonstration data. Wait for PostgreSQL to be healthy before running migrations. In another terminal, enter `frontend`, run `npm ci` and `npm run dev`, then open http://localhost:5173. The API listens on port 8080. Stop processes with Ctrl+C and run `docker compose stop postgres` from the root to preserve database data.

## Verification
From `backend`, run `go test ./...` and `go vet ./...`. Integration tests require `TEST_DATABASE_URL` pointing to a dedicated disposable PostgreSQL database. They are skipped when it is unset. Never point these tests at production.

From `frontend`, run `npm test` and `npm run build`. The build includes TypeScript checks. The frontend Docker image can be built with `docker build -t opengov-frontend ./frontend` from the root.

## Changes
Add numbered migrations for schema changes. Update OpenAPI and both translation resources when relevant. Run the relevant tests and describe any skipped checks. Commit and push only after approval.
