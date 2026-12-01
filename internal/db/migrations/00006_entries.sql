-- +goose Up
-- weebs' own copy of a Title (ADR-0001), stored when it is first added to an
-- Entry, as the Title Builder made it.
CREATE TABLE titles (
    id        text        PRIMARY KEY,
    data      jsonb       NOT NULL,
    stored_at timestamptz NOT NULL
);

-- An Entry is a Group's or a User's commitment to watch some or all Seasons
-- of a Title; each has at most one Entry per Title.
CREATE TABLE entries (
    id            bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    title_id      text        NOT NULL REFERENCES titles (id),
    group_id      bigint      REFERENCES groups (id) ON DELETE CASCADE,
    user_id       bigint      REFERENCES users (id) ON DELETE CASCADE,
    status        text        NOT NULL DEFAULT 'planning'
        CHECK (status IN ('planning', 'watching', 'completed', 'paused', 'dropped')),
    private       boolean     NOT NULL DEFAULT false,
    hidden_scores boolean     NOT NULL,
    created_at    timestamptz NOT NULL,
    CHECK ((group_id IS NULL) <> (user_id IS NULL))
);

CREATE UNIQUE INDEX entries_group_title ON entries (group_id, title_id) WHERE group_id IS NOT NULL;
CREATE UNIQUE INDEX entries_user_title ON entries (user_id, title_id) WHERE user_id IS NOT NULL;

-- The Seasons an Entry covers, by the Season's id in the Title. A Movie's
-- Entry has none.
CREATE TABLE entry_seasons (
    entry_id  bigint NOT NULL REFERENCES entries (id) ON DELETE CASCADE,
    season_id text   NOT NULL,
    PRIMARY KEY (entry_id, season_id)
);

-- +goose Down
DROP TABLE entry_seasons;
DROP TABLE entries;
DROP TABLE titles;
