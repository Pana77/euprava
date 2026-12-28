# API

## Current public endpoints
The OpenAPI document for the implemented catalog is [openapi.yaml](openapi.yaml). Base URL for local development is `http://localhost:8080`.

| Method | Path | Purpose |
| --- | --- | --- |
| GET | /health/live | Process liveness |
| GET | /health/ready | Database readiness |
| GET | /api/v1/datasets | Search published datasets |
| GET | /api/v1/datasets/{id} | Read metadata |
| GET | /api/v1/datasets/{id}/records | Preview current published records |
| GET | /api/v1/datasets/{id}/statistics | Numeric summaries and record count |
| GET | /api/v1/datasets/{id}/download-info | Relative download URLs and export limit |
| GET | /api/v1/datasets/{id}/download | Export matching rows |
| GET | /api/v1/datasets/{id}/versions | List published versions |
| GET | /api/v1/datasets/{id}/versions/{versionId}/validation | Read a published version validation report |

Catalog parameters include `query`, `category`, `publisher`, `format`, `publishedFrom`, `publishedTo`, `updatedFrom`, `updatedTo`, `sort`, `page`, and `limit`. Dates use YYYY-MM-DD. Sort values are updated, published, and title. Page size is bounded to 100. All current datasets support both CSV and JSON.

Records accept a query and pagination. Downloads accept `format=csv` or `format=json` and an optional query. Exports are limited to 10000 matching rows. Invalid parameters return 400, missing datasets return 404, and server failures return 500.

## Protected endpoints
See [SSO](SSO.md) for account, subscription, notification and publication routes. The proposed [MUP contract](openapi-mup.yaml) documents service submissions and administrator approval. The contract requires agreement with the MUP developer.
