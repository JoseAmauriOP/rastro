-- +goose Up
CREATE TYPE application_platform AS ENUM ('gupy');

CREATE TABLE applications (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id bigint NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    platform application_platform NOT NULL,
    external_job_id text,
    job_url text,
    job_title text NOT NULL,
    company text NOT NULL,
    applied_at timestamptz NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (user_id, platform, external_job_id)
);

-- +goose Down
DROP TABLE applications;
DROP TYPE application_platform;
