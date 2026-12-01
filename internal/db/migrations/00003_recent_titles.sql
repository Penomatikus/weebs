-- +goose Up
-- The Titles a User opened most recently, at most five per User, for the
-- start page. Name, cover and kind are kept as they were when opened, so the
-- start page needs no Catalogue.
CREATE TABLE recent_titles (
    user_id   bigint      NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    title_id  text        NOT NULL,
    name      text        NOT NULL,
    cover_url text        NOT NULL,
    movie     boolean     NOT NULL,
    seasons   integer     NOT NULL,
    viewed_at timestamptz NOT NULL,
    PRIMARY KEY (user_id, title_id)
);

-- +goose Down
DROP TABLE recent_titles;
