// Package app is the App API: the single public interface of weebs. Every
// behaviour in the spec is reachable through it, acting as a given User.
// It reaches the outside world only through its ports (Clock, the primary and
// secondary Catalogue, and later the Notifier), which tests replace with
// fakes.
package app

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Penomatikus/weebs/internal/clock"
)

// Deps are what the App API needs from the outside world.
type Deps struct {
	// DB is the Postgres pool holding weebs' own data.
	DB *pgxpool.Pool
	// Clock tells the App the current time.
	Clock clock.Clock
	// Primary is the primary Catalogue (Kitsu).
	Primary PrimaryCatalogue
	// Secondary is the secondary Catalogue (TMDB). When nil, Titles are
	// built from the primary Catalogue alone.
	Secondary SecondaryCatalogue
}

// App is the App API.
type App struct {
	db        *pgxpool.Pool
	clock     clock.Clock
	primary   PrimaryCatalogue
	secondary SecondaryCatalogue
	showcase  showcase
	names     nameIndex
	logos     logoCache
}

// New returns an App using deps.
func New(deps Deps) *App {
	return &App{db: deps.DB, clock: deps.Clock, primary: deps.Primary, secondary: deps.Secondary}
}

// Health reports whether the App can reach its database.
func (a *App) Health(ctx context.Context) error {
	return a.db.Ping(ctx)
}
