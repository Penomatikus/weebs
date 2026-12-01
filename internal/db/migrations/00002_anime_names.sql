-- +goose Up
-- The names of the primary Catalogue's most popular anime, which search
-- compares misspelled queries against to suggest what was meant. Every name
-- of an entry is a row; rank is the entry's popularity, from 0.
CREATE TABLE anime_names (
    entry_id text    NOT NULL,
    rank     integer NOT NULL,
    name     text    NOT NULL
);

-- When anime_names was last fetched; at most one row.
CREATE TABLE anime_names_refresh (
    id           boolean     PRIMARY KEY DEFAULT true CHECK (id),
    refreshed_at timestamptz NOT NULL
);

-- +goose Down
DROP TABLE anime_names_refresh;
DROP TABLE anime_names;
