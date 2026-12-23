# Database design

## Current schema
The initial migration is `backend/migrations/001_initial.sql`. The migration runner records applied filenames in `schema_migrations` and uses a PostgreSQL advisory transaction lock.

| Table | Responsibility |
| --- | --- |
| publishers | Institutions responsible for datasets |
| users | Unique external identity by issuer and subject |
| publisher_memberships | Many-to-many user and publisher membership |
| categories | Catalog category names |
| datasets | Publisher, metadata, status and timestamps |
| dataset_categories | Many-to-many dataset and category links |
| dataset_versions | Numbered versions belonging to a dataset |
| dataset_records | JSONB rows keyed by version and row number |
| validation_reports | Version-linked validation results |

A dataset belongs to one publisher and can have several categories and versions. Each version can contain many records and validation reports. The public catalog selects the latest published version. Foreign keys and uniqueness constraints protect relationships.

## Planned extensions
Migration 002 adds subscriptions, notifications, delivery preferences, and notification jobs. Integration submissions require a future migration. The internal workflow validates versions before publication and creates notification jobs in the same transaction. Authenticated write routes remain pending. Store notification jobs atomically with publication when that workflow is added.

## Migration practice
Add a new numbered SQL file for each schema change. Do not edit an applied migration. Run migrations against a disposable database in tests. The demo seed is separate from migrations and must remain optional.
