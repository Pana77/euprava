# OpenGov Serbia – Open Data Portal

A university project for discovering, inspecting, exporting, and publishing public datasets. The portal is developed independently from the MUP Citizens system. Both systems are intended to use a shared Keycloak realm and exchange public data through documented REST contracts.

## Project status

The portal includes a PostgreSQL-backed catalog, a Serbian React interface, Keycloak SSO, publication workflows, subscriptions and notifications. MUP submission endpoints are implemented against a proposed contract. The separate MUP application is not connected. See [Backend setup](backend/README.md) for local startup instructions.

## Technology stack

| Area | Technology |
| --- | --- |
| Backend | Go, Gin, PostgreSQL |
| Frontend | React, TypeScript, Vite |
| Identity | Keycloak, OpenID Connect, OAuth 2.0 |
| Infrastructure | Docker Compose |
| API contract | OpenAPI |

## Repository guide

- `backend/` contains the Go API, database migrations, and optional demo seed.
- `frontend/` contains the React application and localization resources.
- `infrastructure/` is reserved for additional service configuration.
- `docs/` contains architecture, database, integration, and delivery plans.

## Documentation

- [Architecture](docs/architecture.md)
- [Database design](docs/database.md)
- [Proposed MUP integration contracts](docs/integrations.md)
- [Development roadmap](docs/roadmap.md)
- [API guide](docs/API.md)
- [Security](docs/SECURITY.md)
- [Integration boundaries](docs/INTEGRATION.md)
- [Development](docs/DEVELOPMENT.md)
- [Single sign-on](docs/SSO.md)

## Conventions

Source code, technical documentation, API names, and commit messages use English. The user interface will support Serbian Latin and Cyrillic, with Latin as the default. Keep secrets and local environment files out of Git. Review changes and run the relevant tests before committing.

## Getting started

Install Docker Desktop with Compose. In PowerShell, from the repository root, copy `.env.example` to `.env` and replace each `CHANGE_ME` with a local URL-safe password. Then run

```powershell
docker compose --profile app up -d --build --wait
docker compose --profile app ps
docker compose --profile app exec backend /app/seed
```

Open http://localhost:5173. The seed is optional and inserts labeled demonstration datasets. API readiness is at http://localhost:8080/health/ready and Keycloak administration at http://localhost:8081. For a demo account, follow [SSO](docs/SSO.md) to create a user and assign roles. No account password is included in the repository.

Run `docker compose --profile app down` to stop services while preserving volumes. See [Windows deployment](docs/DEPLOYMENT.md) for complete setup, troubleshooting and test commands, and [development](docs/DEVELOPMENT.md) for running Go and Node locally. See [MUP integration](docs/INTEGRATION.md) for configuration.

Version baseline: [Technology versions](docs/versions.md).
