# MUP integration

## Boundary
OpenGov and MUP Citizens are independently developed. The teammate must approve schemas, authentication scopes, and privacy rules before the contract is final. No live MUP connection exists.

## OpenGov to MUP
The public catalog, metadata, statistics, and download endpoints are implemented under `/api/v1/datasets`. See [API](API.md) and [OpenAPI](openapi.yaml). MUP can read these resources through HTTP. Postman can demonstrate the OpenGov side independently.

## MUP to OpenGov
The proposed endpoint is `POST /api/v1/integrations/mup/submissions`. It is not implemented. Use a confidential Keycloak client with a service account and restricted audience and permissions. Validate a strict aggregate schema, reject unexpected fields, and record submission history. Use an external identifier and payload hash for idempotency. Require approval before publication.

Never transfer personal or sensitive citizen records. Agree on minimum group sizes, suppression rules, allowed fields, error responses, and retention with the teammate. Example payloads in [the original proposal](integrations.md) are illustrative.

## Verification
Test OpenGov endpoints against PostgreSQL. Add contract tests with a controlled mock when the submission endpoint exists. A passing contract test does not establish a live connection to the teammate's application.
