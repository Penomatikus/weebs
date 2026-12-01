package app

import (
	"context"
	"errors"

	"github.com/Penomatikus/weebs/internal/catalogue"
)

// PrimaryCatalogue is the App's port to the primary Catalogue (Kitsu). The
// production adapter is kitsu.Client; tests use catalogtest.Kitsu.
type PrimaryCatalogue interface {
	// Search returns the entries matching query, best match first, without
	// relations or details.
	Search(ctx context.Context, query string) ([]catalogue.Entry, error)
	// FetchChain returns entry id and the entries reachable from it through
	// sequel and prequel relations, with relations but without details.
	FetchChain(ctx context.Context, id string) ([]catalogue.Entry, error)
	// FetchGraph returns everything titlebuilder.Build needs for entry id.
	FetchGraph(ctx context.Context, id string) ([]catalogue.Entry, error)
	// Popular returns the n most popular entries, most popular first,
	// without relations or details.
	Popular(ctx context.Context, n int) ([]catalogue.Entry, error)
}

// SecondaryCatalogue is the App's port to the secondary Catalogue (TMDB),
// which names Titles and Episodes in German, summarises them in German, gives
// runtimes, fills gaps in the primary's Episodes, and holds the animated
// shows and movies the primary doesn't list. The production adapter is tmdb.Client; tests use catalogtest.TMDB.
type SecondaryCatalogue interface {
	// FindShow returns the TV show named like name whose first episode aired
	// within a day of firstAired, without seasons or streaming, or
	// catalogue.ErrNotFound.
	FindShow(ctx context.Context, name, firstAired string) (catalogue.Show, error)
	// FindMovie returns the movie named like name released within a day of
	// released, without runtime or streaming, or catalogue.ErrNotFound.
	FindMovie(ctx context.Context, name, released string) (catalogue.Show, error)
	// SearchAnimation returns the animated TV shows and movies matching
	// query, best match first, without seasons, runtime or streaming.
	SearchAnimation(ctx context.Context, query string) ([]catalogue.Show, error)
	// FetchShow returns TV show id with its regular seasons and their
	// episodes and where it streams, or catalogue.ErrNotFound.
	FetchShow(ctx context.Context, id int) (catalogue.Show, error)
	// FetchMovie returns movie id with its runtime and where it streams, or
	// catalogue.ErrNotFound.
	FetchMovie(ctx context.Context, id int) (catalogue.Show, error)
	// ProviderLogos returns the logo of every streaming service it knows,
	// by the service's name.
	ProviderLogos(ctx context.Context) (map[string]string, error)
}

// ErrNoTitle means the Catalogue has no Title for the id asked for: it
// doesn't know the entry, or the entry is something weebs doesn't track,
// such as a music video.
var ErrNoTitle = errors.New("app: no such Title")

// ErrCatalogueUnavailable means the primary Catalogue couldn't be reached or
// gave an unusable answer.
var ErrCatalogueUnavailable = errors.New("app: the Catalogue is unavailable")
