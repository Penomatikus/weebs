package app

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
)

// maxRecentTitles is how many recently opened Titles weebs remembers per
// User.
const maxRecentTitles = 5

// RecentTitle is a Title a User opened recently, as it was then.
type RecentTitle struct {
	// ID is the Title's id, for its page.
	ID string
	// Name is the Title's name.
	Name string
	// CoverURL is the Title's cover art; empty when it has none.
	CoverURL string
	// Movie is true for a Movie.
	Movie bool
	// Seasons is how many Seasons the Title has; 0 for a Movie.
	Seasons int
}

// ErrInvalidRecentTitle means a Title to remember lacks its id or name, has
// overlong values or a cover that isn't an https URL.
var ErrInvalidRecentTitle = errors.New("app: invalid recent Title")

// RememberTitle records that u opened Title r just now, for RecentTitles. The
// Title page calls it once it shows the Title, so merely preloading a page
// (as the frontend does when the pointer rests on a link) doesn't count. r
// comes from the page, which has the Title already, so remembering costs no
// Catalogue request; it only ever shows up in u's own list.
func (a *App) RememberTitle(ctx context.Context, u User, r RecentTitle) error {
	if !validRecentTitle(r) {
		return ErrInvalidRecentTitle
	}
	return a.rememberTitle(ctx, u, r)
}

// validRecentTitle reports whether r can be remembered.
func validRecentTitle(r RecentTitle) bool {
	cover := r.CoverURL == "" || strings.HasPrefix(r.CoverURL, "https://")
	return r.ID != "" && len(r.ID) <= 100 && r.Name != "" && len(r.Name) <= 500 &&
		len(r.CoverURL) <= 2000 && cover && r.Seasons >= 0 && r.Seasons <= 1000
}

// RecentTitles returns the Titles u opened most recently, most recent first,
// at most maxRecentTitles. Opening a Title again moves it to the front.
func (a *App) RecentTitles(ctx context.Context, u User) ([]RecentTitle, error) {
	rows, err := a.db.Query(ctx, `
		SELECT title_id, name, cover_url, movie, seasons FROM recent_titles
		WHERE user_id = $1
		ORDER BY viewed_at DESC, title_id
		LIMIT $2`, u.ID, maxRecentTitles)
	if err != nil {
		return nil, fmt.Errorf("recent titles: %w", err)
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (RecentTitle, error) {
		var r RecentTitle
		err := row.Scan(&r.ID, &r.Name, &r.CoverURL, &r.Movie, &r.Seasons)
		return r, err
	})
}

// rememberTitle records that u opened r now, keeping only u's
// maxRecentTitles most recent.
func (a *App) rememberTitle(ctx context.Context, u User, r RecentTitle) error {
	return pgx.BeginFunc(ctx, a.db, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `
			INSERT INTO recent_titles (user_id, title_id, name, cover_url, movie, seasons, viewed_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7)
			ON CONFLICT (user_id, title_id) DO UPDATE SET
				name = excluded.name, cover_url = excluded.cover_url, movie = excluded.movie,
				seasons = excluded.seasons, viewed_at = excluded.viewed_at`,
			u.ID, r.ID, r.Name, r.CoverURL, r.Movie, r.Seasons, a.clock.Now())
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `
			DELETE FROM recent_titles WHERE user_id = $1 AND title_id NOT IN (
				SELECT title_id FROM recent_titles WHERE user_id = $1
				ORDER BY viewed_at DESC, title_id LIMIT $2)`, u.ID, maxRecentTitles)
		return err
	})
}
