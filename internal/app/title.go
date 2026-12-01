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
// German, with runtimes, with gaps filled from the secondary one, and with
// the logos of the streaming services it has. Any Season's id gives the same
// Title. Nothing is stored. A Title in an Entry is weebs' stored copy
// instead (see titleForEntry), found by the Title's own id.
//
// A Title the primary Catalogue doesn't list, found by Search with an id from
// the secondary Catalogue, is built from the secondary Catalogue alone.
//
// It returns ErrNoTitle when there is no such Title and
// ErrCatalogueUnavailable when the primary Catalogue fails (or the secondary,
// for a Title only it lists). When only the secondary Catalogue fails, a
// Title is built from the primary alone.
func (a *App) Title(ctx context.Context, id string) (Title, error) {
	if a.db != nil {
		if t, ok, err := a.storedTitle(ctx, id); err != nil || ok {
			return t, err
		}
	}
	t, err := a.title(ctx, id)
	if err != nil {
		return Title{}, err
	}
	a.addLogos(ctx, &t)
	return t, nil
}

// title builds Title id, without the streaming services' logos.
func (a *App) title(ctx context.Context, id string) (Title, error) {
	if ref, ok := parseSecondaryID(id); ok {
		return a.secondaryTitle(ctx, ref)
	}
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
	return titlebuilder.Build(id, entries, a.fetchSecondary(ctx, t, show))
}

// findSecondary returns the secondary Catalogue's listing of t, without
// seasons or runtime: the movie for a Movie, else the TV show. It is nil when there is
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

// fetchSecondary returns all of found, the secondary Catalogue's listing of
// t: with its seasons and episodes, or a movie's runtime. When that fails it
// returns found as it is.
func (a *App) fetchSecondary(ctx context.Context, t Title, found *catalogue.Show) *catalogue.Show {
	fetch := a.secondary.FetchShow
	if found.Movie {
		fetch = a.secondary.FetchMovie
	}
	full, err := fetch(ctx, found.ID)
	if err != nil {
		secondaryFailed(ctx, t, err)
		return found
	}
	return &full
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
