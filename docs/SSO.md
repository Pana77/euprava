# Keycloak and SSO

## Local setup

Copy `.env.example` to `.env` and replace each `CHANGE_ME` with a separate local password. Keep the file out of Git. Docker Compose starts a dedicated Keycloak database and imports the `opengov` realm on first startup. The import does not overwrite an existing realm.

From PowerShell in the repository root:

```powershell
Copy-Item .env.example .env
# Edit .env before continuing.
docker compose up -d postgres keycloak
docker compose ps
Get-Content .env | Where-Object { $_ -match '^[A-Z_]+=' } | ForEach-Object {
  $key, $value = $_ -split '=', 2
  [Environment]::SetEnvironmentVariable($key, $value, 'Process')
}
Set-Location backend
go run ./cmd/migrate
go run ./cmd/seed
go run ./cmd/server
```

In another terminal start the frontend with `npm ci` and `npm run dev` in `frontend`. Open http://localhost:5173. Keycloak administration is at http://localhost:8081. Use the local bootstrap administrator credentials from .env.

Create a development user in the opengov realm, set a non-temporary password in the Credentials tab, and assign realm roles in Role mapping. Assign `citizen` for subscriptions. Assign `data_publisher` and the appropriate publisher membership for version uploads. Assign `administrator` only to users allowed to review and publish. Roles are not granted automatically.

## Flow

The public `opengov-frontend` client uses Authorization Code Flow with S256 PKCE. Keycloak redirects to the application after login. The JavaScript adapter keeps access tokens in memory. It refreshes them before protected requests and clears the local session if refresh fails. Logout redirects through Keycloak and returns to the application.

The API verifies RS256 signatures using the realm JWKS and checks issuer, audience `opengov-api`, expiration, and access-token type. Role checks run on the server. Publisher version uploads also require membership in the dataset's publisher. The browser's role display is for navigation only.

The local issuer is http://localhost:8081/realms/opengov. For a containerized backend, keep the public issuer and set OIDC_JWKS_URL to http://keycloak:8080/realms/opengov/protocol/openid-connect/certs on the Compose network. Use HTTPS and trusted hostnames in deployed environments.

## MUP client

The teammate should register a separate public OIDC client named `mup-frontend` in the same realm. Enable Standard Flow and S256 PKCE, disable implicit and direct password grants, and register only the actual MUP redirect URIs and web origins. Configure the MUP API audience separately. Do not share client credentials with a browser.

The existing realm session enables SSO when the MUP client redirects to Keycloak. The MUP application is not connected or tested here. A future machine client for aggregated submissions needs a separate confidential client and limited permissions.

## Protected routes

- `GET /api/v1/me` requires a valid access token.
- `GET /api/v1/me/subscriptions`, `GET /api/v1/me/notifications`, `PATCH /api/v1/me/notification-preferences` and subscription POST/DELETE routes require citizen.
- `POST /api/v1/datasets/{id}/versions` requires data_publisher and publisher membership.
- `GET /api/v1/admin/datasets` and `POST /api/v1/admin/datasets/{id}/versions/{versionId}/publish` require administrator.

## Verification

Go tests use a controlled JWKS endpoint to check valid, expired, wrong-issuer, wrong-audience and wrong-type tokens and role rejection. Frontend tests exercise adapter initialization, login/logout calls and refresh failure.

For a real local smoke test, start the services and API as above. In a PowerShell terminal with KEYCLOAK_ADMIN_USERNAME and KEYCLOAK_ADMIN_PASSWORD loaded from .env, run `go run ./cmd/ssosmoke` from backend. The command creates and deletes a temporary user and exercises PKCE, token verification, role rejection, and logout. Run it only against the local development realm. It does not test the MUP application.
