-- +goose Up
CREATE TYPE application_status AS ENUM (
    'applied',
    'in_review',
    'interview',
    'offer',
    'rejected',
    'withdrawn',
    'no_response'
);

CREATE TABLE status_events (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    application_id bigint NOT NULL REFERENCES applications (id) ON DELETE CASCADE,
    status application_status NOT NULL,
    occurred_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX status_events_application_id_occurred_at_idx
    ON status_events (application_id, occurred_at DESC);

-- +goose Down
DROP TABLE status_events;
DROP TYPE application_status;
