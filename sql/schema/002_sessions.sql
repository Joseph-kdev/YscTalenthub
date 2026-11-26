-- +goose Up
CREATE TABLE sessions (
    id VARCHAR(64) NOT NULL PRIMARY KEY,
    user_id UUID REFERENCES users(id) ON DELETE CASCADE,
    data JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    last_activity_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX sessionsTb_last_activity_index ON sessions(last_activity_at);
CREATE INDEX sessionsTb_created_at_index ON sessions(created_at);

-- +goose Down
DROP INDEX sessionsTb_last_activity_index;
DROP INDEX sessionsTb_created_at_index;
DROP TABLE sessions;