# Local deployment on Windows 10

This setup is intended for university demonstrations on a local computer. It uses development Keycloak and HTTP on loopback. A public deployment requires HTTPS, managed secrets and additional hardening.

## Prerequisites

Install Docker Desktop with WSL 2 and Docker Compose v2. Start Docker Desktop and wait for the engine to be ready. The full Compose profile includes Go, Node.js and their build dependencies in container images, so separate host installations are unnecessary. Git is needed to clone the repository.

## First startup

In PowerShell, run the following commands. Choose a directory where you want to keep the repository.

```powershell
git clone https://github.com/Pana77/euprava.git
Set-Location euprava
Copy-Item .env.example .env
notepad .env
```

Before continuing, replace every `CHANGE_ME` in `.env` with a local password. Use URL-safe values such as randomly generated hexadecimal strings. The password in `DATABASE_URL` must match `POSTGRES_PASSWORD` for host development. Set a local Keycloak administrator username and password. Do not commit or share the file.

```powershell
docker version
docker compose version
docker compose --profile app up -d --build --wait
docker compose --profile app ps
```

Compose starts PostgreSQL and a separate Keycloak database, imports the development realm on first startup, runs migrations, and starts the API and frontend. The migration container exits successfully after applying migrations. The other services should be healthy.

Optionally load labeled demonstration datasets

```powershell
docker compose --profile app exec backend /app/seed
Start-Process http://localhost:5173
```

The API readiness endpoint is http://localhost:8080/health/ready and Keycloak administration is at http://localhost:8081. Follow [SSO](SSO.md) to create a local demonstration user and assign roles. Publisher uploads also require institution membership.

## Verification

```powershell
Invoke-RestMethod http://localhost:8080/health/ready
Invoke-RestMethod http://localhost:5173/api/v1/datasets
docker compose --profile app logs migrate backend frontend keycloak
docker compose --profile app exec frontend npm test
docker compose --profile app exec frontend npm run build
```

For host Go tests and disposable PostgreSQL integration tests, see [Development](DEVELOPMENT.md). Integration tests are skipped without `TEST_DATABASE_URL`. Never use a database containing valuable data for tests.

## Stop and troubleshoot

```powershell
docker compose --profile app down
```

This preserves database volumes. If a port is in use, stop the conflicting local process or container after checking its ownership. If Keycloak is unhealthy, inspect `docker compose logs keycloak`. Realm import does not overwrite an existing realm. If credentials change after database initialization, existing database volumes retain their original credentials. Back up data before any deliberate volume removal.
