# OpenGov Serbia – Open Data Portal

A university project for discovering, inspecting, exporting, and publishing public datasets. The portal is developed independently from the MUP Citizens system. Both systems are intended to use a shared Keycloak realm and exchange public data through documented REST contracts.

## Project status

The portal includes a PostgreSQL-backed catalog, a Serbian React interface, Keycloak SSO, publication workflows, subscriptions and notifications. MUP submission endpoints are implemented against a proposed contract. The separate MUP application is not connected. See [Backend setup](backend/README.md) for local startup instructions.

## Planned stack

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

Follow the [development guide](docs/DEVELOPMENT.md) for Windows startup and test commands. Compose runs PostgreSQL and Keycloak. See [SSO](docs/SSO.md) and [MUP integration](docs/INTEGRATION.md) for configuration.

Version baseline: [Technology versions](docs/versions.md).
