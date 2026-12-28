CREATE TABLE mup_submissions (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    client_id text NOT NULL,
    external_id uuid NOT NULL,
    payload_hash text NOT NULL,
    payload jsonb NOT NULL,
    status text NOT NULL DEFAULT 'pending_review' CHECK (status IN ('pending_review', 'published')),
    dataset_id uuid REFERENCES datasets(id),
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (client_id, external_id)
);
CREATE TABLE mup_submission_events (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    submission_id uuid NOT NULL REFERENCES mup_submissions(id),
    event text NOT NULL CHECK (event IN ('received', 'published')),
    actor text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);
