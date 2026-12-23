# OpenGov Serbia – Open Data Portal

A university project for discovering, inspecting, exporting, and publishing public datasets. The portal is developed independently from the MUP Citizens system. Both systems are intended to use a shared Keycloak realm and exchange public data through documented REST contracts.

## Project status

Phase 2 provides the Go API foundation, PostgreSQL migrations, health endpoints, and initial tests. Phase 3 adds a responsive frontend with a demonstration catalog and Serbian localization. Authentication and live dataset features are planned for later phases. See [Backend setup](backend/README.md) for local startup instructions.

## Planned stack

| Area | Technology |
| --- | --- |
| Backend | Go, Gin, PostgreSQL |
| Frontend | React, TypeScript, Vite |
| Identity | Keycloak, OpenID Connect, OAuth 2.0 |
| Infrastructure | Docker Compose |
| API contract | OpenAPI |

## Repository guide

- `backend/` contains the planned Go API and database migrations.
- `frontend/` contains the planned React application.
- `infrastructure/` contains local service configuration.
- `docs/` contains architecture, database, integration, and delivery plans.

## Documentation

- [Architecture](docs/architecture.md)
- [Database design](docs/database.md)
- [Proposed MUP integration contracts](docs/integrations.md)
- [Development roadmap](docs/roadmap.md)

## Conventions

Source code, technical documentation, API names, and commit messages use English. The user interface will support Serbian Latin and Cyrillic, with Latin as the default. Keep secrets and local environment files out of Git. Review changes and run the relevant tests before committing.

## Getting started

Follow the roadmap to implement the application in small phases. Startup commands and environment setup will be documented when the corresponding services are available.

Version baseline: [Technology versions](docs/versions.md).
