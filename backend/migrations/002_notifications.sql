CREATE TABLE subscriptions (
    user_id uuid NOT NULL REFERENCES users(id),
    dataset_id uuid NOT NULL REFERENCES datasets(id),
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, dataset_id)
);
CREATE TABLE notification_preferences (
    user_id uuid PRIMARY KEY REFERENCES users(id),
    in_app_enabled boolean NOT NULL DEFAULT true
);
CREATE TABLE notification_jobs (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id uuid NOT NULL REFERENCES users(id),
    version_id uuid NOT NULL REFERENCES dataset_versions(id),
    created_at timestamptz NOT NULL DEFAULT now(),
    processed_at timestamptz,
    UNIQUE (user_id, version_id)
);
CREATE TABLE notifications (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id uuid NOT NULL REFERENCES users(id),
    version_id uuid NOT NULL REFERENCES dataset_versions(id),
    created_at timestamptz NOT NULL DEFAULT now(),
    read_at timestamptz,
    UNIQUE (user_id, version_id)
);
CREATE INDEX notification_jobs_pending_idx ON notification_jobs(created_at) WHERE processed_at IS NULL;
CREATE INDEX subscriptions_dataset_idx ON subscriptions(dataset_id);
