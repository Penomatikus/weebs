package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/Penomatikus/weebs/internal/catalogue"
	"github.com/Penomatikus/weebs/internal/titlebuilder"
)

// Title is a whole anime as weebs shows it: Seasons with their Episodes, or
// a Movie, and the Related Titles listed under it.
type Title = titlebuilder.Title

// Season is one run of a Title's Episodes.
type Season = titlebuilder.Season

// Episode is one instalment of a Season.
type Episode = titlebuilder.Episode

// RelatedTitle points at a Movie, special or OVA connected to a Title.
type RelatedTitle = titlebuilder.RelatedTitle

// Title returns the Title that the Catalogue entry id belongs to, built live
// from the primary Catalogue, named, summarised and with Episode titles in
// German, with runtimes, and with gaps filled from the secondary one. Any
// Season's id gives the same Title. Nothing is stored.
//
// It returns ErrNoTitle when there is no such Title and
// ErrCatalogueUnavailable when the primary Catalogue fails. When only the
// secondary Catalogue fails, the Title is built from the primary alone.
func (a *App) Title(ctx context.Context, id string) (Title, error) {
	entries, err := a.primary.FetchGraph(ctx, id)
	if err != nil {
		return Title{}, primaryError(err)
	}
	t, err := titlebuilder.Build(id, entries, nil)
	if err != nil {
		return Title{}, buildError(err)
	}
	show := a.findSecondary(ctx, t)
	if show == nil {
		return t, nil
	}
	if t.Movie {
		show.Runtime = a.fetchRuntime(ctx, t, show.ID)
	} else {
		show.Seasons = a.fetchSeasons(ctx, t, show.ID)
	}
	return titlebuilder.Build(id, entries, show)
}

// findSecondary returns the secondary Catalogue's listing of t, without
// episodes: the movie for a Movie, else the TV show. It is nil when there is
// none or the secondary Catalogue is missing or fails.
func (a *App) findSecondary(ctx context.Context, t Title) *catalogue.Show {
	if a.secondary == nil || t.StartDate == "" {
		return nil
	}
	find := a.secondary.FindShow
	if t.Movie {
		find = a.secondary.FindMovie
	}
	show, err := find(ctx, t.OriginalName, t.StartDate)
	if errors.Is(err, catalogue.ErrNotFound) {
		return nil
	}
	if err != nil {
		secondaryFailed(ctx, t, err)
		return nil
	}
	return &show
}

// fetchSeasons returns the seasons of the secondary Catalogue's show id for
// t, or none when it fails.
func (a *App) fetchSeasons(ctx context.Context, t Title, id int) []catalogue.ShowSeason {
	seasons, err := a.secondary.FetchSeasons(ctx, id)
	if err != nil {
		secondaryFailed(ctx, t, err)
	}
	return seasons
}

// fetchRuntime returns the runtime of the secondary Catalogue's movie id for
// t, or 0 when it fails.
func (a *App) fetchRuntime(ctx context.Context, t Title, id int) int {
	runtime, err := a.secondary.FetchRuntime(ctx, id)
	if err != nil {
		secondaryFailed(ctx, t, err)
	}
	return runtime
}

func secondaryFailed(ctx context.Context, t Title, err error) {
	slog.WarnContext(ctx, "secondary Catalogue failed; using the primary alone", "title", t.ID, "err", err)
}

// primaryError turns a primary Catalogue error into ErrNoTitle or
// ErrCatalogueUnavailable.
func primaryError(err error) error {
	if errors.Is(err, catalogue.ErrNotFound) {
		return fmt.Errorf("%w: %w", ErrNoTitle, err)
	}
	return fmt.Errorf("%w: %w", ErrCatalogueUnavailable, err)
}

// buildError turns a Title Builder error into ErrNoTitle.
func buildError(err error) error {
	if errors.Is(err, titlebuilder.ErrNotFound) || errors.Is(err, titlebuilder.ErrNotATitle) {
		return fmt.Errorf("%w: %w", ErrNoTitle, err)
	}
	return err
}
