# OpenGov Serbia development instructions

## Scope
This repository contains the OpenGov Serbia open data portal, a university project. MUP Citizens is a separate application maintained by a teammate. Keep changes small, readable, and appropriate for a third-year software engineering student.

## Working rules
- Inspect the repository and relevant documentation before editing. Preserve existing work and avoid unrelated changes.
- Work in incremental phases from [the roadmap](docs/roadmap.md). Explain significant decisions and report actual test results.
- Never claim a feature, external connection, or test is complete without evidence. Mark proposed contracts and unfinished work explicitly.
- Do not commit or push without the user's approval. Use English commit messages following `Commit N: Short description` when approved.
- Keep technical documentation synchronized with implementation. Do not add unnecessary frameworks or abstractions.

## Language and naming
- Use English for source identifiers, comments, logs, backend errors, API documentation, technical documentation, and commit messages.
- Use idiomatic Go package names consisting of short lowercase English words. Exported names use PascalCase, unexported names use camelCase, and initialisms use `ID`, `URL`, and `HTTP` consistently.
- React components use PascalCase. Variables, functions, and object properties use camelCase. JSON API properties use camelCase.
- PostgreSQL tables and columns use snake_case.
- All interface text must be Serbian. Keep translations in `frontend/src/localization/sr-Latn.json` and `sr-Cyrl.json`. Default to Latin. Update both resources when adding interface text.
- Dataset content comes from publishers. Clearly label demonstration data and translate demonstration interface labels.

## Architecture
- Go and Gin serve the REST API under `/api/v1`. PostgreSQL stores metadata and versioned records. Use parameterized SQL and ordered migrations.
- React, TypeScript, and Vite provide the responsive interface. Use a shared API client and accessible controls.
- Docker Compose runs PostgreSQL and Keycloak with a separate database. Full application orchestration remains planned.
- Use Keycloak OIDC Authorization Code Flow with PKCE for the browser. The API must validate access tokens and enforce roles and resource ownership before protected functionality is released.
- See [architecture](docs/architecture.md), [database](docs/database.md), [API](docs/API.md), [security](docs/SECURITY.md), and [integration](docs/INTEGRATION.md).

## Responsibilities
- `backend/cmd/` contains executable entry points for the server, migrations, and optional demo seed.
- `backend/internal/config/` loads environment configuration. `database/` manages database connections.
- `backend/internal/routes/` registers routes. `handlers/` contains HTTP health handlers. `catalog/` currently combines catalog HTTP handlers and repository queries. Separate services when business rules grow.
- `backend/internal/quality/` validates records. `workflow/` contains internal publication and notification logic. `middleware/` handles structured request logging and recovery.
- `backend/migrations/` contains embedded SQL and migration tracking. `backend/seed/` contains opt-in demonstration data.
- `frontend/src/` contains application views, chart components, styles, API clients, and localization.
- `docs/` contains design, API, security, integration, and development guidance.

## Security
- Never commit secrets, real passwords, private keys, access tokens, or personal citizen data. Use local environment files and deployment secret management.
- Validate inputs, bound pagination and uploads, use parameterized SQL, and allowlist sort expressions.
- Publish only approved datasets. Enforce authorization on the server and restrict publishers to their assigned institutions.
- Never log credentials or tokens. Require HTTPS in deployed environments. Configure explicit origins and secure token handling.
- MUP contracts are proposed until agreed with the teammate. Accept only approved anonymized aggregates, never citizen records.

## Verification
- Follow [development instructions](docs/DEVELOPMENT.md). Run Go tests and vet, frontend tests and build, and PostgreSQL integration tests against a disposable database.
- Report skipped tests and unavailable infrastructure. Verify migrations and relevant API behavior after schema changes.
