# Proposed MUP integration contracts

Both workflows require agreement with the MUP developer. No external connection is currently established.

## OpenGov to MUP

MUP may consume the public catalog with `GET /api/v1/datasets`, metadata with `GET /api/v1/datasets/{id}`, statistics with `GET /api/v1/datasets/{id}/statistics`, and download information from dataset metadata. The download endpoint is `GET /api/v1/datasets/{id}/download?format=csv` or `format=json`.

Example request

```http
GET /api/v1/datasets?category=transport&page=1&limit=20
```

Example response shape

```json
{"items":[{"id":"example-id","title":"Transport statistics","downloadFormats":["csv","json"]}],"page":1,"limit":20,"total":1}
```

Identifiers and category semantics are illustrative. Finalize pagination, error schemas, and version behavior with the teammate.

## MUP to OpenGov

Proposed endpoint `POST /api/v1/integrations/mup/submissions` accepts aggregated statistics from an authorized machine client. Use a stable external identifier and payload hash for idempotency. Reject conflicting resubmissions and unexpected fields. Return a submission identifier and review status.

Example request body

```json
{"externalId":"monthly-applications-2026-01","title":"Monthly application statistics","schemaVersion":"1","records":[{"month":"2026-01","count":420}]}
```

Example response body

```json
{"submissionId":"example-id","status":"pending_review"}
```

Validate schema, data types, duplicates, and approved aggregation rules before publication. Never accept personal identifiers or sensitive citizen records. Agree on minimum group sizes, suppression rules, allowed fields, and authentication scopes with the teammate. Require review before publishing. Document both workflows in OpenAPI and test them using contract fixtures without implementing a fake MUP service.
