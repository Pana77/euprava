# MUP integration

The [MUP OpenAPI contract](openapi-mup.yaml) is proposed until both developers agree on the schemas, privacy rules and authentication settings. OpenGov and MUP Citizens are separate applications. No live MUP system is connected.

## OpenGov to MUP

The public REST endpoints require no token:

| Method | Path | Purpose |
| --- | --- | --- |
| GET | /api/v1/datasets | Search and paginate published datasets |
| GET | /api/v1/datasets/{id} | Read metadata |
| GET | /api/v1/datasets/{id}/statistics | Read numeric summaries |
| GET | /api/v1/datasets/{id}/download-info | Read relative CSV and JSON download URLs |
| GET | /api/v1/datasets/{id}/download?format=csv | Download records |

For example, request `GET http://localhost:8080/api/v1/datasets?page=1&limit=20`. Use an ID returned by the catalog for the other requests. See [API](API.md) for filters and limits.

## MUP to OpenGov

Send `POST /api/v1/integrations/mup/submissions` with a bearer access token and JSON:

```json
{"externalId":"94b472a2-24e5-4bda-9f32-c227c803e15a","series":"monthly_applications","records":[{"month":"2026-01","count":42}]}
```

The external ID is a randomly generated UUID for this submission. Supported series are `monthly_applications` and `monthly_documents`. Only month and aggregate count are accepted. Each month must be unique, counts must be at least 5, and a submission may contain at most 120 months. Unknown fields are rejected. The sender must suppress small groups before sending. The threshold is a proposed rule and does not guarantee anonymity against inference. Agree on suppression and disclosure review with the teammate before using real statistics.

New submissions return 201 with `submissionId` and `status: pending_review`. An identical retry returns 200. Reusing the ID with different data returns 409. Invalid input returns 400, missing or invalid tokens 401, and insufficient permissions 403. Receipt and publication events are stored.

An administrator reviews submissions with `GET /api/v1/admin/integrations/mup/submissions` and explicitly approves one with `POST /api/v1/admin/integrations/mup/submissions/{id}/publish`. The latter creates a published dataset and version in one transaction. Review the aggregate and privacy rules before approving.

## Service account setup

In the shared Keycloak realm, create a confidential OIDC client named `mup-service`. Enable client authentication and service accounts. Disable browser and password flows. Assign the service account the realm role `mup_submitter` and add an audience mapper for `opengov-api` to its access tokens. Do not assign this role to browser users. The API checks the verified token's issuer, audience, expiry, signature, client ID and role.

The MUP backend obtains a token from `/realms/opengov/protocol/openid-connect/token` using `grant_type=client_credentials` and its client credentials. Store the secret in the MUP server's secret store. Never put it in frontend code or Git. Use HTTPS and trusted hostnames outside local development. The local realm import does not update an existing realm automatically. Configure the role and client in an existing development realm manually.

## Verification

Run `go test ./internal/routes -run TestMUPWorkflows -count=1` with `TEST_DATABASE_URL` pointing to a disposable migrated PostgreSQL database. The test uses a controlled MUP caller, signed test tokens and real HTTP requests to OpenGov. It checks rejection, retries, review, publication and public downloads. It cannot establish a live connection to the teammate's system.
