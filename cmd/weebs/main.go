// Command weebs runs the weebs server: the JSON API under /api and, when built
// with -tags frontend, the SvelteKit app for every other path.
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Penomatikus/weebs/internal/app"
	"github.com/Penomatikus/weebs/internal/catalogue/kitsu"
	"github.com/Penomatikus/weebs/internal/catalogue/tmdb"
	"github.com/Penomatikus/weebs/internal/clock"
	"github.com/Penomatikus/weebs/internal/db"
	"github.com/Penomatikus/weebs/internal/httpapi"
	"github.com/Penomatikus/weebs/web"
)

// devSetup prepares a local dev build, e.g. by creating the local admin. It is
// set only when built with -tags dev (see dev.go) and is nil in deploy builds.
var devSetup func(context.Context, *app.App) error

func main() {
	if err := run(); err != nil {
		slog.Error("weebs stopped", "err", err)
		os.Exit(1)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		return errors.New("DATABASE_URL is not set")
	}
	addr := os.Getenv("WEEBS_ADDR")
	if addr == "" {
		addr = ":8484"
	}

	pool, err := db.Open(ctx, dbURL)
	if err != nil {
		return err
	}
	defer pool.Close()
	if err := db.Migrate(ctx, pool); err != nil {
		return err
	}

	a := app.New(app.Deps{
		DB:        pool,
		Clock:     clock.System{},
		Primary:   kitsu.New(catalogueHTTP, kitsu.DefaultBaseURL),
		Secondary: secondaryCatalogue(os.Getenv("WEEBS_TMDB_TOKEN")),
	})
	if devSetup != nil {
		if err := devSetup(ctx, a); err != nil {
			return err
		}
	}
	// Search suggests names from this list; fetching it takes a while.
	a.RefreshNamesIfStale(ctx)
	frontend, err := web.Frontend()
	if err != nil {
		return err
	}
	if frontend == nil {
		slog.Warn("built without the frontend; serving /api only (use the Vite dev server, or build with -tags frontend)")
	}

	srv := &http.Server{
		Addr:              addr,
		Handler:           httpapi.New(a, frontend),
		ReadHeaderTimeout: 10 * time.Second,
	}
	errc := make(chan error, 1)
	go func() {
		slog.Info("listening", "addr", addr)
		errc <- srv.ListenAndServe()
	}()

	select {
	case err := <-errc:
		return err
	case <-ctx.Done():
	}
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return srv.Shutdown(shutdownCtx)
}

// catalogueHTTP is the HTTP client for the Catalogue's APIs.
var catalogueHTTP = &http.Client{Timeout: 20 * time.Second}

// secondaryCatalogue returns TMDB as the secondary Catalogue, or nil when no
// token is set, in which case Titles are built from Kitsu alone.
func secondaryCatalogue(token string) app.SecondaryCatalogue {
	if token == "" {
		slog.Warn("WEEBS_TMDB_TOKEN is not set; Titles are built from Kitsu alone")
		return nil
	}
	return tmdb.New(catalogueHTTP, tmdb.DefaultBaseURL, token)
}
