// Package app is the App API: the single public interface of weebs. Every
// behaviour in the spec is reachable through it, acting as a given User.
// It reaches the outside world only through its ports (Clock, and later the
// Catalogue and Notifier), which tests replace with fakes.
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
}

// App is the App API.
type App struct {
	db    *pgxpool.Pool
	clock clock.Clock
}

// New returns an App using deps.
func New(deps Deps) *App {
	return &App{db: deps.DB, clock: deps.Clock}
}

// Health reports whether the App can reach its database.
func (a *App) Health(ctx context.Context) error {
	return a.db.Ping(ctx)
}
