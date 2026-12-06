-- +goose Up
-- A Group has no owner: its Members are equals (ADR-0002).
CREATE TABLE groups (
    id         bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name       text        NOT NULL,
    created_at timestamptz NOT NULL
);

-- A User's membership of a Group. Leaving keeps the row with left_at set, so
-- a former Member who rejoins picks up where they were.
CREATE TABLE memberships (
    group_id  bigint      NOT NULL REFERENCES groups (id) ON DELETE CASCADE,
    user_id   bigint      NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    joined_at timestamptz NOT NULL,
    left_at   timestamptz,
    PRIMARY KEY (group_id, user_id)
);

CREATE INDEX memberships_user_id ON memberships (user_id);

-- +goose Down
DROP TABLE memberships;
DROP TABLE groups;
