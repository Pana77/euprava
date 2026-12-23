# Technology versions

The following versions are the proposed baseline for development. Exact package versions and container image tags will be locked when each service is introduced. Compatibility of the complete stack has not yet been tested.

| Technology | Baseline |
| --- | --- |
| Go | 1.27.5 |
| Gin | 1.11 |
| PostgreSQL | 18 |
| React | 19 |
| TypeScript | 6 |
| Vite | 8 |
| Node.js | 24 |
| Keycloak | 26.8.4 |
| OpenAPI | 3.0 |

Use supported patch releases and lock dependencies in the relevant module or package lock files. Verify the selected versions together during setup.

## References

- https://go.dev/dl/
- https://gin-gonic.com/en/blog/releases/release111/
- https://www.postgresql.org/support/versioning/
- https://react.dev/versions
- https://www.typescriptlang.org/download/
- https://vite.dev/guide/
- https://www.keycloak.org/downloads
