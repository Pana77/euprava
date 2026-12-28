# Architecture

## Scope and status
OpenGov Serbia is the portal for public datasets. MUP Citizens is a separate application. Their integration is proposed and has not been connected.

## Implemented components
The React and TypeScript frontend uses a Vite development proxy to call the Gin API. The Go server queries PostgreSQL through database/sql and pgx. The API exposes health checks and a read-only public catalog with record previews, statistics, and exports. An optional seed provides explicitly marked demonstration datasets.

The request path is browser, Vite proxy, Gin route, catalog handler, SQL repository, and PostgreSQL. Responses return as JSON or CSV. The catalog package currently contains both HTTP and repository code. Extract business services as publication and authorization rules are added.

## Folder responsibilities
- `backend/cmd/server` starts the HTTP server.
- `backend/cmd/migrate` applies embedded SQL migrations.
- `backend/cmd/seed` loads optional demo data.
- `backend/internal/config` reads environment variables.
- `backend/internal/database` opens and checks the database connection.
- `backend/internal/routes` registers routes and middleware.
- `backend/internal/handlers` implements health checks.
- `backend/internal/catalog` implements public catalog queries and responses.
- `frontend/src/api` contains HTTP client functions. `App.tsx` manages views and `RecordChart.tsx` renders numeric data.
- `frontend/src/localization` contains Serbian translations.

## Workflows and orchestration
The workflow package provides version creation, publication, subscriptions, and notification delivery. The quality package validates schemas and records. Published version history is available through the public API. Protected routes enforce Keycloak roles and publisher membership for version uploads. See [SSO](SSO.md). The Compose app profile starts migrations, the API and frontend alongside PostgreSQL and Keycloak. See [deployment](DEPLOYMENT.md).

Keep the backend a modular monolith. A single deployable API keeps the project understandable and allows clear package boundaries. See [security](SECURITY.md) and [integration](INTEGRATION.md) for planned trust boundaries.
