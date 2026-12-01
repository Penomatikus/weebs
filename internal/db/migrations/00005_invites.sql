-- +goose Up
-- An Invite Link lets one person sign up, or join a Group (signing up first if
-- needed). Only a hash of its token is stored, like a session's.
CREATE TABLE invites (
    token_hash bytea       PRIMARY KEY,
    created_by bigint      NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    group_id   bigint      REFERENCES groups (id) ON DELETE CASCADE,
    created_at timestamptz NOT NULL,
    expires_at timestamptz NOT NULL,
    used_at    timestamptz,
    used_by    bigint      REFERENCES users (id) ON DELETE SET NULL
);

-- +goose Down
DROP TABLE invites;
