CREATE TABLE publishers (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    name text NOT NULL UNIQUE,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE users (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    issuer text NOT NULL,
    subject text NOT NULL,
    UNIQUE (issuer, subject)
);
CREATE TABLE publisher_memberships (
    user_id uuid NOT NULL REFERENCES users(id),
    publisher_id uuid NOT NULL REFERENCES publishers(id),
    PRIMARY KEY (user_id, publisher_id)
);
CREATE TABLE categories (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    name text NOT NULL UNIQUE
);
CREATE TABLE datasets (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    publisher_id uuid NOT NULL REFERENCES publishers(id),
    title text NOT NULL,
    description text NOT NULL DEFAULT '',
    status text NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'published', 'archived')),
    published_at timestamptz,
    updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE dataset_categories (
    dataset_id uuid NOT NULL REFERENCES datasets(id),
    category_id uuid NOT NULL REFERENCES categories(id),
    PRIMARY KEY (dataset_id, category_id)
);
CREATE TABLE dataset_versions (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    dataset_id uuid NOT NULL REFERENCES datasets(id),
    version_number integer NOT NULL CHECK (version_number > 0),
    schema_definition jsonb NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    published_at timestamptz,
    UNIQUE (dataset_id, version_number)
);
CREATE TABLE dataset_records (
    version_id uuid NOT NULL REFERENCES dataset_versions(id),
    row_number integer NOT NULL CHECK (row_number > 0),
    data jsonb NOT NULL,
    PRIMARY KEY (version_id, row_number)
);
CREATE TABLE validation_reports (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    version_id uuid NOT NULL REFERENCES dataset_versions(id),
    passed boolean NOT NULL,
    issues jsonb NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX datasets_publisher_idx ON datasets(publisher_id);
CREATE INDEX datasets_published_idx ON datasets(published_at);
