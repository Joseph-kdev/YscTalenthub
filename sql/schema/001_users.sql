-- +goose Up
CREATE TYPE user_role AS ENUM ('admin', 'talent', 'employer', 'viewer');
CREATE TYPE status_level AS ENUM ('pending', 'verified', 'rejected', 'suspended');

CREATE TABLE users (
    id UUID PRIMARY KEY,
    email TEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    role user_role NOT NULL DEFAULT 'viewer',
    status status_level NOT NULL DEFAULT 'pending',
    email_confirm_date TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL
);

-- +goose Down
DROP TABLE users;
DROP TYPE user_role;
DROP TYPE status_level;