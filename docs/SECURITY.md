# Security

## Current controls
SQL values are passed as parameters. Sort expressions are selected from an allowlist. The catalog validates UUIDs, pagination, date formats, and export formats. Public reads select published datasets and versions only. CSV exports escape leading spreadsheet formula characters. Local environment files and key material are ignored by Git.

## Required before protected features
Internal workflow methods require a trusted caller. They must only be exposed after authentication and authorization are implemented. The current HTTP API has no authentication or authorization. Do not expose administrative or write routes until Keycloak token verification and role checks are implemented. Validate signature, issuer, audience, expiration, and allowed algorithms using trusted JWKS. Restrict publisher operations to assigned institutions. Use separate service credentials and narrow permissions for MUP submissions.

Use Authorization Code Flow with PKCE for the browser. Keep access tokens in memory and handle expiration through the OIDC client. Never log tokens, passwords, personal information, or sensitive request bodies. Review request logging before accepting sensitive inputs.

## Deployment
Use HTTPS, explicit allowed origins, request size limits, appropriate timeouts, and environment-managed secrets. Keep databases private in deployed environments. Review dependency updates and test authorization failures. MUP submissions must contain only approved aggregated data with privacy thresholds agreed with the teammate.

## Limitations
The current Compose file is for local PostgreSQL development. Keycloak is configured for local development. Production TLS and deployment hardening remain pending. Do not deploy the current development setup as a production service.
