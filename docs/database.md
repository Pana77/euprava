# Database design

This is the proposed logical schema. SQL migrations will be created during backend development.

| Table | Purpose and key relationships |
| --- | --- |
| `users` | Local identity reference, unique by OIDC issuer and subject |
| `publishers` | Institutions responsible for datasets |
| `publisher_memberships` | Associates users with authorized publishers |
| `categories` | Catalog categories |
| `datasets` | Metadata, publisher reference, status, and current published version |
| `dataset_categories` | Many-to-many dataset and category links |
| `dataset_versions` | Immutable content versions, schema, creation time, and publication state |
| `dataset_records` | Structured rows linked to a version, stored as JSONB |
| `validation_reports` | Version-linked validation results and issue counts |
| `subscriptions` | Unique user and dataset pairs |
| `notifications` | User notification history and read state |
| `notification_preferences` | User delivery settings |
| `notification_jobs` | Pending deliveries, retry state, and deduplication keys |
| `integration_submissions` | Source, external identifier, payload hash, review state, and resulting version reference |

Use primary and foreign keys, unique constraints for version numbers within a dataset, and timestamps in UTC. Index dataset publication dates, publisher references, category links, and version records. Use PostgreSQL text search for catalog queries. Store record schemas with their versions so validation and historical previews remain reproducible.

Start with bounded uploads and moderate dataset sizes. Published content is immutable. Publication and notification-job creation should be atomic. Retention and deletion rules require a separate decision before implementation.
