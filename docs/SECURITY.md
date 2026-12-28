# Security

## Current controls
SQL values are passed as parameters. Sort expressions are selected from an allowlist. The catalog validates UUIDs, pagination, date formats, and export formats. Public reads select published datasets and versions only. CSV exports escape leading spreadsheet formula characters. Local environment files and key material are ignored by Git.

## Protected features
Protected routes validate Keycloak access tokens and enforce server-side roles and publisher membership. Validate signature, issuer, audience, expiration, and allowed algorithms using trusted JWKS. Restrict publisher operations to assigned institutions. Use separate service credentials and narrow permissions for MUP submissions.

Use Authorization Code Flow with PKCE for the browser. Keep access tokens in memory and handle expiration through the OIDC client. Never log tokens, passwords, personal information, or sensitive request bodies. Review request logging before accepting sensitive inputs.

## Deployment
Use HTTPS, explicit allowed origins, request size limits, appropriate timeouts, and environment-managed secrets. Keep databases private in deployed environments. Review dependency updates and test authorization failures. MUP submissions must contain only approved aggregated data with privacy thresholds agreed with the teammate.

## Limitations
The Compose app profile is for local development and demonstrations. Keycloak runs in development mode. Production TLS and deployment hardening remain pending. Do not deploy the current development setup as a production service.
