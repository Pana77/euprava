# Architecture

## Scope

OpenGov Serbia provides a public dataset catalog and tools for inspecting, exporting, publishing, and following datasets. MUP Citizens is an independent application owned by the other team member. Integration contracts are proposed until both developers agree on them.

## Components

The React application calls a versioned REST API implemented with Go and Gin. PostgreSQL stores metadata, versioned records, validation results, subscriptions, and notifications. Keycloak provides authentication through OpenID Connect. Docker Compose will run the local services.

Use a modular monolith for the backend. Handlers parse requests and map responses. Services enforce business rules and authorization. Repositories use parameterized SQL to access PostgreSQL. Middleware handles token verification, request logging, and shared HTTP concerns. Configuration comes from environment variables.

## Frontend

Separate pages, reusable components, API clients, hooks, types, authentication, and localization. Use a white and blue design with clear navigation, responsive layouts, accessible controls, and visible focus states. The default locale is `sr-Latn`, with `sr-Cyrl` available through a language switch. Keep technical identifiers and documentation in English. Clearly label demonstration data.

## Identity and authorization

Use one Keycloak realm named `opengov` and separate public OIDC clients for OpenGov and MUP. The browser uses Authorization Code Flow with PKCE. The API validates access-token signatures using trusted realm keys and checks issuer, audience, and expiration. Configure the API audience in Keycloak and use the same issuer URL from the browser and containers.

The `citizen` role manages personal subscriptions. The `data_publisher` role manages datasets belonging to its assigned publisher. The `administrator` role reviews submissions and manages publication. Enforce ownership and role checks in the backend. Identify users by the token subject and issuer.

Machine integration will use a separate confidential client with narrowly scoped permissions. Secrets remain outside source control. The MUP team must confirm client configuration and scopes.

## Data lifecycle

Create a draft dataset and upload a structured CSV or JSON version. Validate required metadata, schema, types, missing values, and duplicates. Store the report. Publish only versions that pass required checks and review. Published versions remain immutable. On publication, create notification jobs in the same transaction as the version change. A worker delivers in-app notifications with retry and deduplication. Email delivery can be added through a configured adapter.

## Planned API

All application routes use `/api/v1`. Public routes include `GET /datasets`, `GET /datasets/{id}`, and the dataset `records`, `statistics`, `download`, and `versions` subresources. Version detail and validation reports use `GET /datasets/{id}/versions/{versionId}` and its `validation` subresource. Catalog reference routes include `GET /categories` and `GET /publishers`.

Publisher routes include `POST /datasets`, `POST /datasets/{id}/versions`, and `POST /datasets/{id}/publish`. Personal routes include `POST` and `DELETE /datasets/{id}/subscriptions`, `GET /me/subscriptions`, `GET /me/notifications`, and `PATCH /me/notification-preferences`. Integration submission uses `POST /integrations/mup/submissions`. Health endpoints are `/health/live` and `/health/ready` outside the API prefix.

Define request and response schemas in OpenAPI as endpoints are implemented. Use consistent errors, bounded pagination, allowlisted sorting, and appropriate HTTP status codes. Public endpoints return published data only. Export supports the same applicable filters as record previews.

## Local infrastructure

Compose will run PostgreSQL, Keycloak, the backend, and the frontend. Use separate databases and database users for Keycloak and OpenGov. Add health checks, persistent database storage, and an explicit migration step. Configure a shared Keycloak hostname reachable by both browser and containers. Development-only credentials belong in local environment files.

## Security and testing

Use request size limits, input validation, parameterized queries, explicit CORS origins, and safe CSV export handling. Avoid logging tokens or sensitive payloads. Test service rules, API behavior against PostgreSQL, token rejection, role and ownership checks, frontend interactions, and both integration contracts. Check Compose startup and health endpoints before release.
